package com.eastsirius.arsenal;

import android.Manifest;
import android.annotation.SuppressLint;
import android.bluetooth.BluetoothAdapter;
import android.bluetooth.BluetoothDevice;
import android.bluetooth.BluetoothGatt;
import android.bluetooth.BluetoothGattCallback;
import android.bluetooth.BluetoothGattCharacteristic;
import android.bluetooth.BluetoothGattDescriptor;
import android.bluetooth.BluetoothGattService;
import android.bluetooth.BluetoothManager;
import android.bluetooth.BluetoothProfile;
import android.bluetooth.le.BluetoothLeScanner;
import android.bluetooth.le.ScanCallback;
import android.bluetooth.le.ScanResult;
import android.bluetooth.le.ScanSettings;
import android.content.Context;
import android.content.pm.PackageManager;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.util.Base64;

import androidx.core.content.ContextCompat;

import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;
import com.getcapacitor.annotation.Permission;
import com.getcapacitor.annotation.PermissionCallback;

import java.io.IOException;
import java.util.ArrayDeque;
import java.util.List;
import java.util.Locale;
import java.util.Queue;
import java.util.UUID;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * 得力 Q1A 蓝牙标签打印机 Capacitor 插件。
 *
 * 支持：BLE 扫描、连接/断开、状态通知、96×240 1-bit 标签打印。
 * 打印机协议实现见 {@link DeliProtocol}。
 */
@SuppressLint("MissingPermission")
@CapacitorPlugin(
    name = "DeliPrinter",
    permissions = {
        @Permission(
            alias = "ble",
            strings = {
                Manifest.permission.BLUETOOTH_SCAN,
                Manifest.permission.BLUETOOTH_CONNECT,
            }
        ),
        @Permission(
            alias = "location",
            strings = {Manifest.permission.ACCESS_FINE_LOCATION}
        ),
    }
)
public class DeliPrinterPlugin extends Plugin {

    private static final int CONNECT_TIMEOUT_MS = 15000;
    private static final int DEFAULT_SCAN_TIMEOUT_MS = 10000;

    private final Handler mainHandler = new Handler(Looper.getMainLooper());
    private final ExecutorService commandExecutor = Executors.newSingleThreadExecutor();
    private final Object printLock = new Object();

    private BluetoothManager bluetoothManager;
    private BluetoothAdapter bluetoothAdapter;

    private volatile BluetoothGatt gatt;
    private volatile BluetoothGattCharacteristic writeCharacteristic;
    private volatile int negotiatedMtu = 23;
    private volatile boolean connected = false;
    private volatile boolean connecting = false;
    private volatile boolean printing = false;
    private volatile String connectedAddress = null;
    private volatile String connectedName = null;

    private final Queue<BluetoothGattCharacteristic> notifyQueue = new ArrayDeque<>();
    private BluetoothGattCharacteristic pendingNotifyCharacteristic;
    private PluginCall connectCall;
    private Runnable connectTimeoutRunnable;

    private boolean scanning = false;
    private Runnable scanStopRunnable;

    @Override
    public void load() {
        Context context = getContext();
        bluetoothManager = (BluetoothManager) context.getSystemService(Context.BLUETOOTH_SERVICE);
        bluetoothAdapter = bluetoothManager == null ? null : bluetoothManager.getAdapter();
    }

    @Override
    protected void handleOnDestroy() {
        stopScanInternal(false);
        removeConnectTimeout();
        rejectPendingConnect("DESTROYED", "插件已销毁");
        closeGattInternal();
        commandExecutor.shutdownNow();
        super.handleOnDestroy();
    }

    // ------------------------------------------------------------------
    // 权限与可用性
    // ------------------------------------------------------------------

    private boolean hasBlePermissions() {
        Context context = getContext();
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            return ContextCompat.checkSelfPermission(context, Manifest.permission.BLUETOOTH_SCAN)
                    == PackageManager.PERMISSION_GRANTED
                && ContextCompat.checkSelfPermission(context, Manifest.permission.BLUETOOTH_CONNECT)
                    == PackageManager.PERMISSION_GRANTED;
        }
        return ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_FINE_LOCATION)
            == PackageManager.PERMISSION_GRANTED;
    }

    private boolean hasBleHardware() {
        return bluetoothAdapter != null
            && getContext().getPackageManager().hasSystemFeature(PackageManager.FEATURE_BLUETOOTH_LE);
    }

    private boolean isBluetoothEnabled() {
        if (bluetoothAdapter == null) return false;
        try {
            return bluetoothAdapter.isEnabled();
        } catch (SecurityException error) {
            return false;
        }
    }

    private void fillAvailability(JSObject result) {
        boolean supported = hasBleHardware();
        boolean permissionGranted = supported && hasBlePermissions();
        result.put("supported", supported);
        result.put("enabled", supported && (permissionGranted ? isBluetoothEnabled() : false));
        result.put("permissionGranted", permissionGranted);
    }

    @PluginMethod
    public void availability(PluginCall call) {
        JSObject result = new JSObject();
        fillAvailability(result);
        call.resolve(result);
    }

    @PluginMethod
    public void requestPermissions(PluginCall call) {
        if (!hasBleHardware()) {
            JSObject result = new JSObject();
            result.put("granted", false);
            call.resolve(result);
            return;
        }
        if (hasBlePermissions()) {
            JSObject result = new JSObject();
            result.put("granted", true);
            call.resolve(result);
            return;
        }
        String alias = Build.VERSION.SDK_INT >= Build.VERSION_CODES.S ? "ble" : "location";
        requestPermissionForAlias(alias, call, "blePermissionCallback");
    }

    @PermissionCallback
    private void blePermissionCallback(PluginCall call) {
        JSObject result = new JSObject();
        result.put("granted", hasBlePermissions());
        call.resolve(result);
    }

    private String availabilityError() {
        if (!hasBleHardware()) return "UNSUPPORTED";
        if (!hasBlePermissions()) return "PERMISSION_REQUIRED";
        if (!isBluetoothEnabled()) return "BLUETOOTH_DISABLED";
        return null;
    }

    private String availabilityErrorMessage(String code) {
        if ("UNSUPPORTED".equals(code)) return "当前设备不支持低功耗蓝牙";
        if ("PERMISSION_REQUIRED".equals(code)) return "需要蓝牙权限才能使用标签打印机";
        if ("BLUETOOTH_DISABLED".equals(code)) return "请先开启手机蓝牙";
        return "蓝牙不可用";
    }

    // ------------------------------------------------------------------
    // 扫描
    // ------------------------------------------------------------------

    private final ScanCallback scanCallback = new ScanCallback() {
        @Override
        public void onScanResult(int callbackType, ScanResult result) {
            if (result == null || result.getDevice() == null) return;
            BluetoothDevice device = result.getDevice();
            String name = null;
            if (result.getScanRecord() != null) {
                name = result.getScanRecord().getDeviceName();
            }
            if (name == null || name.trim().isEmpty()) {
                try {
                    name = device.getName();
                } catch (SecurityException ignored) {
                    /* permission revoked */
                }
            }
            if (name == null || name.trim().isEmpty()) return;
            String upper = name.toUpperCase(Locale.ROOT);
            boolean match = upper.contains("Q1A")
                || upper.contains("Q1")
                || upper.contains("DELI")
                || upper.startsWith("SS_");
            if (!match) return;

            JSObject data = new JSObject();
            data.put("name", name);
            data.put("address", device.getAddress());
            data.put("rssi", result.getRssi());
            notifyListeners("scanResult", data);
        }

        @Override
        public void onScanFailed(int errorCode) {
            mainHandler.post(() -> {
                runningOnMainStopScan(errorCode);
            });
        }
    };

    private void runningOnMainStopScan(int errorCode) {
        if (scanStopRunnable != null) {
            mainHandler.removeCallbacks(scanStopRunnable);
            scanStopRunnable = null;
        }
        scanning = false;
        JSObject data = new JSObject();
        data.put("reason", "error");
        data.put("errorCode", errorCode);
        notifyListeners("scanFinished", data);
    }

    @PluginMethod
    public void startScan(PluginCall call) {
        String error = availabilityError();
        if (error != null) {
            call.reject(availabilityErrorMessage(error), error);
            return;
        }
        stopScanInternal(false);

        BluetoothLeScanner scanner = bluetoothAdapter.getBluetoothLeScanner();
        if (scanner == null) {
            call.reject("无法启动蓝牙扫描", "SCAN_FAILED");
            return;
        }
        int timeoutMs = call.getInt("timeoutMs", DEFAULT_SCAN_TIMEOUT_MS);
        timeoutMs = Math.max(2000, Math.min(30000, timeoutMs));

        ScanSettings settings = new ScanSettings.Builder()
            .setScanMode(ScanSettings.SCAN_MODE_LOW_LATENCY)
            .build();
        try {
            scanner.startScan(null, settings, scanCallback);
        } catch (Exception exception) {
            call.reject("扫描失败：" + safeMessage(exception), "SCAN_FAILED");
            return;
        }
        scanning = true;
        scanStopRunnable = () -> stopScanInternal(true);
        mainHandler.postDelayed(scanStopRunnable, timeoutMs);
        call.resolve();
    }

    @PluginMethod
    public void stopScan(PluginCall call) {
        stopScanInternal(true);
        call.resolve();
    }

    private void stopScanInternal(boolean emitFinished) {
        if (scanStopRunnable != null) {
            mainHandler.removeCallbacks(scanStopRunnable);
            scanStopRunnable = null;
        }
        if (!scanning) return;
        scanning = false;
        try {
            if (bluetoothAdapter != null && hasBlePermissions()) {
                BluetoothLeScanner scanner = bluetoothAdapter.getBluetoothLeScanner();
                if (scanner != null) scanner.stopScan(scanCallback);
            }
        } catch (Exception ignored) {
            /* bluetooth turned off or permission revoked */
        }
        if (emitFinished) {
            JSObject data = new JSObject();
            data.put("reason", "stopped");
            notifyListeners("scanFinished", data);
        }
    }

    // ------------------------------------------------------------------
    // 连接
    // ------------------------------------------------------------------

    private final BluetoothGattCallback gattCallback = new BluetoothGattCallback() {
        @Override
        public void onConnectionStateChange(BluetoothGatt gatt, int status, int newState) {
            mainHandler.post(() -> handleConnectionStateChange(gatt, status, newState));
        }

        @Override
        public void onMtuChanged(BluetoothGatt gatt, int mtu, int status) {
            mainHandler.post(() -> handleMtuChanged(gatt, mtu, status));
        }

        @Override
        public void onServicesDiscovered(BluetoothGatt gatt, int status) {
            mainHandler.post(() -> handleServicesDiscovered(gatt, status));
        }

        @Override
        public void onDescriptorWrite(BluetoothGatt gatt, BluetoothGattDescriptor descriptor, int status) {
            mainHandler.post(() -> {
                if (gatt != DeliPrinterPlugin.this.gatt) return;
                pendingNotifyCharacteristic = null;
                enableNextNotification();
            });
        }

        @Override
        public void onCharacteristicChanged(BluetoothGatt gatt, BluetoothGattCharacteristic characteristic) {
            byte[] value = characteristic.getValue();
            handleNotification(characteristic.getUuid(), value);
        }

        @Override
        public void onCharacteristicChanged(
            BluetoothGatt gatt,
            BluetoothGattCharacteristic characteristic,
            byte[] value
        ) {
            handleNotification(characteristic.getUuid(), value);
        }
    };

    @PluginMethod
    public void connect(PluginCall call) {
        String address = call.getString("address");
        if (address == null || address.trim().isEmpty()) {
            call.reject("缺少蓝牙地址", "INVALID_ADDRESS");
            return;
        }
        String error = availabilityError();
        if (error != null) {
            call.reject(availabilityErrorMessage(error), error);
            return;
        }
        address = address.trim().toUpperCase(Locale.ROOT);

        if (connecting || connected) {
            disconnectInternal();
        }
        stopScanInternal(false);

        BluetoothDevice device;
        try {
            device = bluetoothAdapter.getRemoteDevice(address);
        } catch (IllegalArgumentException exception) {
            call.reject("无效的蓝牙地址", "INVALID_ADDRESS");
            return;
        }

        String name = safeDeviceName(device);
        connecting = true;
        connectCall = call;
        emitConnectionState("connecting", address, name, null);

        scheduleConnectTimeout();
        try {
            BluetoothGatt newGatt = device.connectGatt(
                getContext(),
                false,
                gattCallback,
                BluetoothDevice.TRANSPORT_LE
            );
            if (newGatt == null) {
                connecting = false;
                connectCall = null;
                removeConnectTimeout();
                emitConnectionState("error", address, name, "无法发起蓝牙连接");
                call.reject("无法发起蓝牙连接", "CONNECT_FAILED");
                return;
            }
            gatt = newGatt;
        } catch (Exception exception) {
            connecting = false;
            connectCall = null;
            removeConnectTimeout();
            String message = "连接失败：" + safeMessage(exception);
            emitConnectionState("error", address, name, message);
            call.reject(message, "CONNECT_FAILED");
        }
    }

    private void scheduleConnectTimeout() {
        removeConnectTimeout();
        connectTimeoutRunnable = () -> {
            if (connectCall == null) return;
            failConnect("CONNECT_TIMEOUT", "连接超时，请确认打印机已开机并在附近");
        };
        mainHandler.postDelayed(connectTimeoutRunnable, CONNECT_TIMEOUT_MS);
    }

    private void removeConnectTimeout() {
        if (connectTimeoutRunnable != null) {
            mainHandler.removeCallbacks(connectTimeoutRunnable);
            connectTimeoutRunnable = null;
        }
    }

    private void handleConnectionStateChange(BluetoothGatt callbackGatt, int status, int newState) {
        if (callbackGatt != gatt) return;
        if (newState == BluetoothProfile.STATE_CONNECTED) {
            boolean requested = false;
            try {
                requested = callbackGatt.requestMtu(247);
            } catch (Exception ignored) {
                /* fall through */
            }
            if (!requested) {
                // 某些机型不支持 MTU 协商，直接用默认 MTU 继续
                handleMtuChanged(callbackGatt, 23, BluetoothGatt.GATT_SUCCESS);
            }
            return;
        }
        if (newState == BluetoothProfile.STATE_DISCONNECTED) {
            boolean wasConnecting = connecting;
            String address = connectedAddress;
            String name = connectedName;
            if (address == null && callbackGatt != null && callbackGatt.getDevice() != null) {
                address = callbackGatt.getDevice().getAddress();
            }
            closeGattInternal();
            connectedAddress = null;
            connectedName = null;
            removeConnectTimeout();

            String message = status == BluetoothGatt.GATT_SUCCESS
                ? null
                : "蓝牙连接已断开（状态 " + status + "）";
            emitConnectionState(wasConnecting ? "error" : "disconnected", address, name, message);
            rejectPendingConnect(
                "CONNECTION_FAILED",
                message == null ? "蓝牙连接已断开" : message
            );
        }
    }

    private void handleMtuChanged(BluetoothGatt callbackGatt, int mtu, int status) {
        if (callbackGatt != gatt) return;
        negotiatedMtu = status == BluetoothGatt.GATT_SUCCESS ? mtu : 23;
        try {
            callbackGatt.discoverServices();
        } catch (Exception exception) {
            failConnect("SERVICE_DISCOVERY_FAILED", "服务发现失败：" + safeMessage(exception));
        }
    }

    private void handleServicesDiscovered(BluetoothGatt callbackGatt, int status) {
        if (callbackGatt != gatt) return;
        if (status != BluetoothGatt.GATT_SUCCESS) {
            failConnect("SERVICE_DISCOVERY_FAILED", "服务发现失败（状态 " + status + "）");
            return;
        }
        BluetoothGattService service = callbackGatt.getService(DeliProtocol.SERVICE_UUID);
        if (service == null) {
            failConnect("PRINTER_SERVICE_NOT_FOUND", "该设备不是得力 Q1A 标签打印机（缺少打印服务）");
            return;
        }
        BluetoothGattCharacteristic write = service.getCharacteristic(DeliProtocol.WRITE_CHAR_UUID);
        if (write == null) {
            failConnect(
                "PRINTER_WRITE_CHARACTERISTIC_NOT_FOUND",
                "该设备不是得力 Q1A 标签打印机（缺少写入特征）"
            );
            return;
        }
        writeCharacteristic = write;

        notifyQueue.clear();
        BluetoothGattCharacteristic statusChar = service.getCharacteristic(DeliProtocol.STATUS_CHAR_UUID);
        BluetoothGattCharacteristic eventChar = service.getCharacteristic(DeliProtocol.EVENT_CHAR_UUID);
        if (statusChar != null) notifyQueue.add(statusChar);
        if (eventChar != null) notifyQueue.add(eventChar);
        pendingNotifyCharacteristic = null;
        enableNextNotification();
    }

    @SuppressWarnings("deprecation")
    private void enableNextNotification() {
        if (gatt == null) return;
        while (!notifyQueue.isEmpty()) {
            BluetoothGattCharacteristic characteristic = notifyQueue.poll();
            try {
                gatt.setCharacteristicNotification(characteristic, true);
                BluetoothGattDescriptor descriptor = characteristic.getDescriptor(DeliProtocol.CCCD_UUID);
                if (descriptor == null) continue;
                descriptor.setValue(BluetoothGattDescriptor.ENABLE_NOTIFICATION_VALUE);
                pendingNotifyCharacteristic = characteristic;
                if (gatt.writeDescriptor(descriptor)) return;
            } catch (SecurityException ignored) {
                /* permission revoked */
            }
            pendingNotifyCharacteristic = null;
        }
        finishConnect();
    }

    private void finishConnect() {
        if (gatt == null) return;
        BluetoothDevice device = gatt.getDevice();
        String address = device.getAddress();
        String name = safeDeviceName(device);
        connecting = false;
        connected = true;
        connectedAddress = address;
        connectedName = name;
        removeConnectTimeout();
        emitConnectionState("connected", address, name, null);

        PluginCall call = connectCall;
        connectCall = null;
        if (call != null) {
            JSObject result = new JSObject();
            result.put("address", address);
            result.put("name", name);
            call.resolve(result);
        }
    }

    private void failConnect(String code, String message) {
        removeConnectTimeout();
        String address = connectedAddress;
        String name = connectedName;
        closeGattInternal();
        connectedAddress = null;
        connectedName = null;
        emitConnectionState("error", address, name, message);
        rejectPendingConnect(code, message);
    }

    private void rejectPendingConnect(String code, String message) {
        PluginCall call = connectCall;
        connectCall = null;
        if (call != null) call.reject(message, code);
    }

    private void handleNotification(UUID uuid, byte[] value) {
        if (value == null) return;
        JSObject data = new JSObject();
        data.put("source", DeliProtocol.STATUS_CHAR_UUID.equals(uuid) ? "status" : "event");
        data.put("hex", toHex(value));
        notifyListeners("printerStatus", data);
    }

    @PluginMethod
    public void disconnect(PluginCall call) {
        disconnectInternal();
        call.resolve();
    }

    private void disconnectInternal() {
        removeConnectTimeout();
        closeGattInternal();
        connectedAddress = null;
        connectedName = null;
        emitConnectionState("disconnected", null, null, null);
        rejectPendingConnect("DISCONNECTED", "已断开连接");
    }

    private void closeGattInternal() {
        connecting = false;
        connected = false;
        BluetoothGatt current = gatt;
        gatt = null;
        writeCharacteristic = null;
        notifyQueue.clear();
        pendingNotifyCharacteristic = null;
        negotiatedMtu = 23;
        if (current != null) {
            try {
                current.disconnect();
            } catch (Exception ignored) {
                /* ignore */
            }
            try {
                current.close();
            } catch (Exception ignored) {
                /* ignore */
            }
        }
    }

    @PluginMethod
    public void status(PluginCall call) {
        JSObject result = new JSObject();
        result.put("connected", connected);
        result.put("connecting", connecting);
        result.put("printing", printing);
        result.put("address", connectedAddress);
        result.put("name", connectedName);
        call.resolve(result);
    }

    // ------------------------------------------------------------------
    // 打印
    // ------------------------------------------------------------------

    @PluginMethod
    public void printLabel(PluginCall call) {
        if (!connected || gatt == null || writeCharacteristic == null) {
            call.reject("打印机未连接", "NOT_CONNECTED");
            return;
        }
        String base64 = call.getString("bitmapBase64");
        if (base64 == null || base64.isEmpty()) {
            call.reject("缺少标签位图数据", "INVALID_LABEL");
            return;
        }
        final byte[] bitmap;
        try {
            bitmap = Base64.decode(base64, Base64.DEFAULT);
            DeliProtocol.validateRaster(bitmap);
        } catch (IllegalArgumentException exception) {
            call.reject("标签位图无效：" + safeMessage(exception), "INVALID_LABEL");
            return;
        }

        int density = call.getInt("density", DeliProtocol.DENSITY_NORMAL);
        density = Math.max(DeliProtocol.DENSITY_LIGHT, Math.min(DeliProtocol.DENSITY_DARK, density));
        int copies = call.getInt("copies", 1);
        if (copies < 1 || copies > DeliProtocol.MAX_COPIES) {
            call.reject("打印份数需在 1-" + DeliProtocol.MAX_COPIES + " 之间", "INVALID_COPIES");
            return;
        }

        synchronized (printLock) {
            if (printing) {
                call.reject("正在打印中，请稍候", "PRINT_BUSY");
                return;
            }
            printing = true;
        }

        final int useDensity = density;
        final int useCopies = copies;
        commandExecutor.execute(() -> {
            try {
                runPrintJob(bitmap, useDensity, useCopies);
                JSObject result = new JSObject();
                result.put("copies", useCopies);
                call.resolve(result);
            } catch (Exception exception) {
                call.reject(safeMessage(exception), "PRINT_FAILED");
            } finally {
                printing = false;
            }
        });
    }

    private void runPrintJob(byte[] bitmap, int density, int copies) throws Exception {
        byte[] continuousStream = DeliProtocol.buildContinuousPrintStream(bitmap);

        if (!writeRaw(DeliProtocol.cmdDensity(density))) {
            throw new IOException("写入打印浓度失败");
        }
        Thread.sleep(150);

        for (int copy = 1; copy <= copies; copy++) {
            if (!connected || gatt == null || writeCharacteristic == null) {
                throw new IOException("打印机连接已断开");
            }
            emitPrintProgress(copy, copies, "printing");

            if (!writeRaw(DeliProtocol.CMD_ENABLE)) {
                throw new IOException("启动打印任务失败");
            }
            Thread.sleep(200);

            if (!writeRaw(DeliProtocol.CMD_WAKEUP)) {
                throw new IOException("唤醒打印机失败");
            }
            Thread.sleep(150);

            if (copy == 1) {
                if (!writeRaw(DeliProtocol.CMD_ALIGN_TOP)) {
                    throw new IOException("标签对齐失败");
                }
                Thread.sleep(400);
            }

            int chunkSize = Math.max(20, Math.min(DeliProtocol.CHUNK_SIZE, negotiatedMtu - 3));
            List<byte[]> chunks = DeliProtocol.splitChunks(continuousStream, chunkSize);
            for (byte[] chunk : chunks) {
                if (!connected) throw new IOException("打印机连接已断开");
                if (!writeRaw(chunk)) {
                    throw new IOException("蓝牙数据发送失败");
                }
                Thread.sleep(DeliProtocol.CHUNK_DELAY_MS);
            }

            long feedMs = (long) Math.max(
                1200.0,
                (DeliProtocol.HEIGHT_PX / 180.0 + 0.4) * 1000.0
            );
            Thread.sleep(feedMs);

            if (copy == copies) {
                if (!writeRaw(DeliProtocol.CMD_EXIT_LABEL)) {
                    throw new IOException("退出标签模式失败");
                }
                Thread.sleep(200);
            }
            if (!writeRaw(DeliProtocol.CMD_FINISH_JOB)) {
                throw new IOException("结束打印任务失败");
            }
            Thread.sleep(400);
        }
        emitPrintProgress(copies, copies, "done");
    }

    /**
     * 写入原始字节到 FF02 特征（Write Without Response）。
     * Android 的 GATT 写操作一次只能挂起一个，遇到忙时短暂重试。
     */
    @SuppressWarnings("deprecation")
    private boolean writeRaw(byte[] data) throws InterruptedException {
        for (int attempt = 0; attempt < 30; attempt++) {
            BluetoothGatt currentGatt = gatt;
            BluetoothGattCharacteristic characteristic = writeCharacteristic;
            if (!connected || currentGatt == null || characteristic == null) return false;
            characteristic.setWriteType(BluetoothGattCharacteristic.WRITE_TYPE_NO_RESPONSE);
            characteristic.setValue(data);
            try {
                if (currentGatt.writeCharacteristic(characteristic)) return true;
            } catch (SecurityException exception) {
                return false;
            }
            Thread.sleep(10);
        }
        return false;
    }

    private void emitPrintProgress(int copy, int copies, String state) {
        JSObject data = new JSObject();
        data.put("copy", copy);
        data.put("copies", copies);
        data.put("state", state);
        notifyListeners("printProgress", data);
    }

    // ------------------------------------------------------------------
    // 事件与工具
    // ------------------------------------------------------------------

    private void emitConnectionState(String state, String address, String name, String message) {
        JSObject data = new JSObject();
        data.put("state", state);
        data.put("address", address);
        data.put("name", name);
        if (message != null) data.put("message", message);
        notifyListeners("connectionState", data);
    }

    private String safeDeviceName(BluetoothDevice device) {
        try {
            String name = device.getName();
            if (name != null && !name.trim().isEmpty()) return name;
        } catch (SecurityException ignored) {
            /* permission revoked */
        }
        return "得力 Q1A";
    }

    private String safeMessage(Exception exception) {
        String message = exception.getMessage();
        return message == null || message.isEmpty() ? exception.toString() : message;
    }

    private String toHex(byte[] bytes) {
        StringBuilder builder = new StringBuilder(bytes.length * 2);
        for (byte value : bytes) {
            builder.append(String.format(Locale.ROOT, "%02X", value & 0xFF));
        }
        return builder.toString();
    }
}
