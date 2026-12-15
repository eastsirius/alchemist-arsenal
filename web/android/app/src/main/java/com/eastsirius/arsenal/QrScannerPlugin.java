package com.eastsirius.arsenal;

import android.Manifest;
import android.app.Activity;
import android.content.Intent;
import android.content.pm.PackageManager;

import androidx.activity.result.ActivityResultLauncher;
import androidx.activity.result.contract.ActivityResultContracts;
import androidx.appcompat.app.AppCompatActivity;
import androidx.core.content.ContextCompat;

import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;
import com.getcapacitor.annotation.Permission;
import com.getcapacitor.annotation.PermissionCallback;

/**
 * Android APP 二维码扫码 Capacitor 插件。
 */
@CapacitorPlugin(
    name = "QrScanner",
    permissions = {
        @Permission(
            alias = "camera",
            strings = {Manifest.permission.CAMERA}
        )
    }
)
public class QrScannerPlugin extends Plugin {

    private ActivityResultLauncher<Intent> scannerLauncher;
    private PluginCall pendingCall;

    @Override
    public void load() {
        Activity activity = getActivity();
        if (activity instanceof AppCompatActivity) {
            scannerLauncher = ((AppCompatActivity) activity).registerForActivityResult(
                new ActivityResultContracts.StartActivityForResult(),
                result -> handleResult(result.getResultCode(), result.getData())
            );
        }
    }

    private boolean hasCameraPermission() {
        return ContextCompat.checkSelfPermission(getContext(), Manifest.permission.CAMERA)
            == PackageManager.PERMISSION_GRANTED;
    }

    @PluginMethod
    public void scan(PluginCall call) {
        if (pendingCall != null) {
            call.reject("扫码正在进行中", "SCAN_BUSY");
            return;
        }
        if (!hasCameraPermission()) {
            requestPermissionForAlias("camera", call, "cameraPermissionCallback");
            return;
        }
        launchScanner(call);
    }

    @PermissionCallback
    private void cameraPermissionCallback(PluginCall call) {
        if (hasCameraPermission()) {
            launchScanner(call);
        } else {
            call.reject("需要相机权限才能扫码", "CAMERA_PERMISSION_DENIED");
        }
    }

    private void launchScanner(PluginCall call) {
        if (scannerLauncher == null) {
            call.reject("当前环境无法启动扫码", "SCAN_FAILED");
            return;
        }
        if (pendingCall != null) {
            call.reject("扫码正在进行中", "SCAN_BUSY");
            return;
        }
        pendingCall = call;
        try {
            scannerLauncher.launch(new Intent(getActivity(), QrScannerActivity.class));
        } catch (Exception error) {
            pendingCall = null;
            call.reject("无法启动扫码", "SCAN_FAILED");
        }
    }

    private void handleResult(int resultCode, Intent data) {
        PluginCall call = pendingCall;
        pendingCall = null;
        if (call == null) return;

        if (resultCode == Activity.RESULT_OK && data != null) {
            String text = data.getStringExtra(QrScannerActivity.EXTRA_TEXT);
            if (text != null && !text.trim().isEmpty()) {
                JSObject result = new JSObject();
                result.put("text", text.trim());
                call.resolve(result);
                return;
            }
            call.reject("未识别到二维码", "SCAN_FAILED");
            return;
        }

        String error = data != null ? data.getStringExtra(QrScannerActivity.EXTRA_ERROR) : null;
        if (error == null) {
            call.reject("用户取消扫码", "SCAN_CANCELLED");
            return;
        }
        if ("CAMERA_PERMISSION_DENIED".equals(error)) {
            call.reject("需要相机权限才能扫码", "CAMERA_PERMISSION_DENIED");
            return;
        }
        call.reject("扫码失败", "SCAN_FAILED");
    }
}
