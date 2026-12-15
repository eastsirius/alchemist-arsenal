package com.eastsirius.arsenal;

import android.Manifest;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.os.Bundle;

import androidx.annotation.NonNull;
import androidx.appcompat.app.AppCompatActivity;
import androidx.camera.core.CameraSelector;
import androidx.camera.core.ImageAnalysis;
import androidx.camera.core.ImageProxy;
import androidx.camera.core.Preview;
import androidx.camera.lifecycle.ProcessCameraProvider;
import androidx.camera.view.PreviewView;
import androidx.core.app.ActivityCompat;
import androidx.core.content.ContextCompat;

import com.google.common.util.concurrent.ListenableFuture;
import com.google.mlkit.vision.barcode.BarcodeScanner;
import com.google.mlkit.vision.barcode.BarcodeScannerOptions;
import com.google.mlkit.vision.barcode.BarcodeScanning;
import com.google.mlkit.vision.barcode.common.Barcode;
import com.google.mlkit.vision.common.InputImage;

import java.util.List;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * 原生相机二维码扫码界面（仅识别二维码）。
 */
public class QrScannerActivity extends AppCompatActivity {

    public static final String EXTRA_TEXT = "text";
    public static final String EXTRA_ERROR = "error";

    private static final int REQUEST_CAMERA = 2001;

    private PreviewView previewView;
    private ExecutorService analysisExecutor;
    private BarcodeScanner scanner;
    private ProcessCameraProvider cameraProvider;
    private boolean handled = false;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        setContentView(R.layout.activity_qr_scanner);
        previewView = findViewById(R.id.preview_view);
        findViewById(R.id.close_button).setOnClickListener(view -> {
            setResult(RESULT_CANCELED);
            finish();
        });

        BarcodeScannerOptions options = new BarcodeScannerOptions.Builder()
            .setBarcodeFormats(Barcode.FORMAT_QR_CODE)
            .build();
        scanner = BarcodeScanning.getClient(options);
        analysisExecutor = Executors.newSingleThreadExecutor();

        if (ContextCompat.checkSelfPermission(this, Manifest.permission.CAMERA)
            != PackageManager.PERMISSION_GRANTED) {
            ActivityCompat.requestPermissions(
                this,
                new String[] {Manifest.permission.CAMERA},
                REQUEST_CAMERA
            );
            return;
        }
        startCamera();
    }

    @Override
    public void onRequestPermissionsResult(
        int requestCode,
        @NonNull String[] permissions,
        @NonNull int[] grantResults
    ) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults);
        if (requestCode != REQUEST_CAMERA) return;
        if (grantResults.length > 0 && grantResults[0] == PackageManager.PERMISSION_GRANTED) {
            startCamera();
        } else {
            finishWithError("CAMERA_PERMISSION_DENIED");
        }
    }

    private void startCamera() {
        ListenableFuture<ProcessCameraProvider> future = ProcessCameraProvider.getInstance(this);
        future.addListener(() -> {
            try {
                cameraProvider = future.get();
                Preview preview = new Preview.Builder().build();
                preview.setSurfaceProvider(previewView.getSurfaceProvider());

                ImageAnalysis analysis = new ImageAnalysis.Builder()
                    .setBackpressureStrategy(ImageAnalysis.STRATEGY_KEEP_ONLY_LATEST)
                    .build();
                analysis.setAnalyzer(analysisExecutor, this::analyzeImage);

                cameraProvider.unbindAll();
                cameraProvider.bindToLifecycle(
                    this,
                    CameraSelector.DEFAULT_BACK_CAMERA,
                    preview,
                    analysis
                );
            } catch (Exception error) {
                finishWithError("SCAN_FAILED");
            }
        }, ContextCompat.getMainExecutor(this));
    }

    private void analyzeImage(ImageProxy imageProxy) {
        if (handled) {
            imageProxy.close();
            return;
        }
        InputImage image;
        try {
            image = InputImage.fromMediaImage(
                imageProxy.getImage(),
                imageProxy.getImageInfo().getRotationDegrees()
            );
        } catch (Exception error) {
            imageProxy.close();
            return;
        }
        scanner.process(image)
            .addOnSuccessListener(this::handleBarcodes)
            .addOnCompleteListener(task -> imageProxy.close());
    }

    private void handleBarcodes(List<Barcode> barcodes) {
        if (handled) return;
        for (Barcode barcode : barcodes) {
            String raw = barcode.getRawValue();
            if (raw != null && !raw.trim().isEmpty()) {
                finishWithText(raw.trim());
                return;
            }
        }
    }

    private void finishWithText(String text) {
        if (handled) return;
        handled = true;
        runOnUiThread(() -> {
            Intent data = new Intent();
            data.putExtra(EXTRA_TEXT, text);
            setResult(RESULT_OK, data);
            finish();
        });
    }

    private void finishWithError(String code) {
        if (handled) return;
        handled = true;
        runOnUiThread(() -> {
            Intent data = new Intent();
            data.putExtra(EXTRA_ERROR, code);
            setResult(RESULT_CANCELED, data);
            finish();
        });
    }

    @Override
    protected void onDestroy() {
        handled = true;
        if (cameraProvider != null) {
            cameraProvider.unbindAll();
            cameraProvider = null;
        }
        if (scanner != null) {
            scanner.close();
            scanner = null;
        }
        if (analysisExecutor != null) {
            analysisExecutor.shutdownNow();
            analysisExecutor = null;
        }
        super.onDestroy();
    }
}
