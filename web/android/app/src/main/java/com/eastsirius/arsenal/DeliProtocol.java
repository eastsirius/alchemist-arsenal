package com.eastsirius.arsenal;

import java.util.ArrayList;
import java.util.List;
import java.util.UUID;

/**
 * 得力 Q1A 蓝牙标签打印机协议编码器（纯 Java，不依赖 Android API，便于单元测试）。
 *
 * 参考公开逆向资料 cuicui-V5/deli-q1a-printer（MIT）：
 * - GATT：服务 0000ff00，写特征 0000ff02，状态通知 0000ff01 / 事件通知 0000ff03
 * - 203 DPI，物理打印头 96 点（12 字节/行），15×30mm 标签走纸 240 行
 * - ESC/POS GS v 0 光栅帧 + 私有控制指令
 */
final class DeliProtocol {

    static final UUID SERVICE_UUID = UUID.fromString("0000ff00-0000-1000-8000-00805f9b34fb");
    static final UUID WRITE_CHAR_UUID = UUID.fromString("0000ff02-0000-1000-8000-00805f9b34fb");
    static final UUID STATUS_CHAR_UUID = UUID.fromString("0000ff01-0000-1000-8000-00805f9b34fb");
    static final UUID EVENT_CHAR_UUID = UUID.fromString("0000ff03-0000-1000-8000-00805f9b34fb");
    static final UUID CCCD_UUID = UUID.fromString("00002902-0000-1000-8000-00805f9b34fb");

    static final int DENSITY_LIGHT = 0;
    static final int DENSITY_NORMAL = 1;
    static final int DENSITY_DARK = 2;

    static final int WIDTH_PX = 96;
    static final int HEIGHT_PX = 240;
    static final int WIDTH_BYTES = WIDTH_PX / 8;
    static final int RASTER_BYTES = WIDTH_BYTES * HEIGHT_PX;

    static final int CHUNK_SIZE = 200;
    static final int CHUNK_DELAY_MS = 12;
    static final int MAX_COPIES = 20;

    // 控制指令（LuckPrinter 协议族）
    static final byte[] CMD_ENABLE = {0x10, (byte) 0xFF, (byte) 0xF1, 0x03};
    static final byte[] CMD_WAKEUP = new byte[12];
    static final byte[] CMD_ALIGN_TOP = {0x1F, 0x11, 0x51};
    static final byte[] CMD_FEED_GAP = {0x1D, 0x0C};
    static final byte[] CMD_EXIT_LABEL = {0x1F, 0x11, 0x50};
    static final byte[] CMD_FINISH_JOB = {0x10, (byte) 0xFF, (byte) 0xF1, 0x45};

    private DeliProtocol() {}

    /**
     * 设置加热浓度。level：0 浅 / 1 标准 / 2 深。
     */
    static byte[] cmdDensity(int level) {
        int safeLevel = Math.max(DENSITY_LIGHT, Math.min(DENSITY_DARK, level));
        return new byte[] {0x10, (byte) 0xFF, 0x10, 0x00, (byte) safeLevel};
    }

    /**
     * ESC/POS GS v 0 光栅帧头：1D 76 30 00 xL xH yL yH。
     */
    static byte[] buildRasterHeader(int widthBytes, int heightPx) {
        if (widthBytes <= 0 || heightPx <= 0) {
            throw new IllegalArgumentException("invalid raster dimensions");
        }
        return new byte[] {
            0x1D, 0x76, 0x30, 0x00,
            (byte) (widthBytes & 0xFF),
            (byte) ((widthBytes >> 8) & 0xFF),
            (byte) (heightPx & 0xFF),
            (byte) ((heightPx >> 8) & 0xFF),
        };
    }

    /**
     * 校验 96×240 的 1-bit 光栅数据（行优先，每行 12 字节，MSB 为最左点）。
     */
    static void validateRaster(byte[] bitmapBytes) {
        if (bitmapBytes == null || bitmapBytes.length != RASTER_BYTES) {
            throw new IllegalArgumentException(
                "label bitmap must be " + WIDTH_PX + "x" + HEIGHT_PX + " 1-bit ("
                    + RASTER_BYTES + " bytes)"
            );
        }
    }

    /**
     * 组装连续打印流：光栅帧头 + 位图数据 + 走纸指令（1D 0C）。
     * 位图与走纸必须连续发送，避免电机中途停顿产生横纹。
     */
    static byte[] buildContinuousPrintStream(byte[] bitmapBytes) {
        return buildContinuousPrintStream(bitmapBytes, WIDTH_BYTES, HEIGHT_PX);
    }

    static byte[] buildContinuousPrintStream(byte[] bitmapBytes, int widthBytes, int heightPx) {
        if (bitmapBytes == null || bitmapBytes.length != widthBytes * heightPx) {
            throw new IllegalArgumentException("bitmap length does not match raster dimensions");
        }
        byte[] header = buildRasterHeader(widthBytes, heightPx);
        byte[] stream = new byte[header.length + bitmapBytes.length + CMD_FEED_GAP.length];
        System.arraycopy(header, 0, stream, 0, header.length);
        System.arraycopy(bitmapBytes, 0, stream, header.length, bitmapBytes.length);
        System.arraycopy(
            CMD_FEED_GAP,
            0,
            stream,
            header.length + bitmapBytes.length,
            CMD_FEED_GAP.length
        );
        return stream;
    }

    /**
     * 按固定大小切分 BLE 写入分片。
     */
    static List<byte[]> splitChunks(byte[] data, int chunkSize) {
        if (chunkSize <= 0) {
            throw new IllegalArgumentException("chunkSize must be positive");
        }
        List<byte[]> chunks = new ArrayList<>();
        if (data == null || data.length == 0) return chunks;
        for (int offset = 0; offset < data.length; offset += chunkSize) {
            int end = Math.min(offset + chunkSize, data.length);
            byte[] chunk = new byte[end - offset];
            System.arraycopy(data, offset, chunk, 0, chunk.length);
            chunks.add(chunk);
        }
        return chunks;
    }
}
