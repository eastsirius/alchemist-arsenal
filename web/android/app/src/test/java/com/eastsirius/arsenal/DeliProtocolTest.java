package com.eastsirius.arsenal;

import static org.junit.Assert.assertArrayEquals;
import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertTrue;
import static org.junit.Assert.fail;

import java.util.Arrays;
import java.util.List;
import org.junit.Test;

public class DeliProtocolTest {

    @Test
    public void densityCommandClampsLevel() {
        assertArrayEquals(
            new byte[] {0x10, (byte) 0xFF, 0x10, 0x00, 0x00},
            DeliProtocol.cmdDensity(-3)
        );
        assertArrayEquals(
            new byte[] {0x10, (byte) 0xFF, 0x10, 0x00, 0x01},
            DeliProtocol.cmdDensity(1)
        );
        assertArrayEquals(
            new byte[] {0x10, (byte) 0xFF, 0x10, 0x00, 0x02},
            DeliProtocol.cmdDensity(9)
        );
    }

    @Test
    public void rasterHeaderMatchesLabelGeometry() {
        assertArrayEquals(
            new byte[] {0x1D, 0x76, 0x30, 0x00, 0x0C, 0x00, (byte) 0xF0, 0x00},
            DeliProtocol.buildRasterHeader(DeliProtocol.WIDTH_BYTES, DeliProtocol.HEIGHT_PX)
        );
        assertEquals(2880, DeliProtocol.RASTER_BYTES);
    }

    @Test
    public void continuousStreamContainsHeaderBitmapAndFeed() {
        byte[] bitmap = new byte[DeliProtocol.RASTER_BYTES];
        Arrays.fill(bitmap, (byte) 0x5A);
        byte[] stream = DeliProtocol.buildContinuousPrintStream(bitmap);

        assertEquals(8 + 2880 + 2, stream.length);
        byte[] header = Arrays.copyOfRange(stream, 0, 8);
        assertArrayEquals(
            new byte[] {0x1D, 0x76, 0x30, 0x00, 0x0C, 0x00, (byte) 0xF0, 0x00},
            header
        );
        assertArrayEquals(
            bitmap,
            Arrays.copyOfRange(stream, 8, 8 + bitmap.length)
        );
        assertArrayEquals(
            new byte[] {0x1D, 0x0C},
            Arrays.copyOfRange(stream, stream.length - 2, stream.length)
        );
    }

    @Test
    public void rejectsInvalidBitmapLength() {
        try {
            DeliProtocol.buildContinuousPrintStream(new byte[100]);
            fail("expected IllegalArgumentException");
        } catch (IllegalArgumentException expected) {
            assertTrue(expected.getMessage().contains("bitmap length"));
        }
    }

    @Test
    public void splitsStreamIntoBleSafeChunks() {
        byte[] data = new byte[2890];
        for (int i = 0; i < data.length; i++) {
            data[i] = (byte) (i & 0xFF);
        }
        List<byte[]> chunks = DeliProtocol.splitChunks(data, DeliProtocol.CHUNK_SIZE);
        assertEquals(15, chunks.size());
        assertEquals(200, chunks.get(0).length);
        assertEquals(90, chunks.get(chunks.size() - 1).length);

        int offset = 0;
        for (byte[] chunk : chunks) {
            assertTrue(chunk.length <= DeliProtocol.CHUNK_SIZE);
            assertArrayEquals(
                Arrays.copyOfRange(data, offset, offset + chunk.length),
                chunk
            );
            offset += chunk.length;
        }
        assertEquals(data.length, offset);
    }
}
