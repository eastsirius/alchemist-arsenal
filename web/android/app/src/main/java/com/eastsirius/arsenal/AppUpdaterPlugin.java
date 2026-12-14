package com.eastsirius.arsenal;

import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.os.Environment;
import android.provider.Settings;

import androidx.core.content.FileProvider;

import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;

import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.util.Locale;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

@CapacitorPlugin(name = "AppUpdater")
public class AppUpdaterPlugin extends Plugin {

    private final ExecutorService executor = Executors.newSingleThreadExecutor();

    @PluginMethod
    public void canInstallPackages(PluginCall call) {
        JSObject result = new JSObject();
        result.put("allowed", canRequestInstall());
        call.resolve(result);
    }

    @PluginMethod
    public void openInstallSettings(PluginCall call) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            Intent intent = new Intent(
                Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                Uri.parse("package:" + getContext().getPackageName())
            );
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            getContext().startActivity(intent);
        }
        call.resolve();
    }

    @PluginMethod
    public void downloadAndInstall(PluginCall call) {
        String url = call.getString("url");
        if (url == null || url.isEmpty()) {
            call.reject("url is required", "INVALID_URL");
            return;
        }
        if (!canRequestInstall()) {
            call.reject("install permission required", "INSTALL_PERMISSION_REQUIRED");
            return;
        }
        String fileName = sanitizeFileName(call.getString("fileName", ""));
        executor.execute(() -> download(url, fileName, call));
    }

    private boolean canRequestInstall() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            return getContext().getPackageManager().canRequestPackageInstalls();
        }
        return true;
    }

    private void download(String urlString, String fileName, PluginCall call) {
        HttpURLConnection connection = null;
        File temp = null;
        File target = null;
        try {
            File dir = getContext().getExternalFilesDir(Environment.DIRECTORY_DOWNLOADS);
            if (dir == null) {
                dir = getContext().getCacheDir();
            }
            if (!dir.exists() && !dir.mkdirs()) {
                throw new IOException("无法创建下载目录");
            }
            target = new File(dir, fileName);
            temp = new File(dir, fileName + ".part");

            connection = (HttpURLConnection) new URL(urlString).openConnection();
            connection.setInstanceFollowRedirects(true);
            connection.setConnectTimeout(15000);
            connection.setReadTimeout(60000);
            connection.setRequestProperty("User-Agent", "AlchemistArsenal-App");
            connection.setRequestProperty("Accept", "application/octet-stream");
            connection.connect();

            int status = connection.getResponseCode();
            if (status < 200 || status >= 400) {
                throw new IOException("下载失败（HTTP " + status + "）");
            }

            long total = connection.getContentLengthLong();
            long written = 0;
            int lastPercent = -1;
            try (
                InputStream input = connection.getInputStream();
                FileOutputStream output = new FileOutputStream(temp)
            ) {
                byte[] buffer = new byte[8192];
                int read;
                while ((read = input.read(buffer)) != -1) {
                    output.write(buffer, 0, read);
                    written += read;
                    if (total > 0) {
                        int percent = (int) Math.min(100, written * 100 / total);
                        if (percent != lastPercent) {
                            lastPercent = percent;
                            emitProgress(percent);
                        }
                    }
                }
            }

            try (FileInputStream check = new FileInputStream(temp)) {
                byte[] header = new byte[2];
                if (check.read(header) != 2 || header[0] != 'P' || header[1] != 'K') {
                    throw new IOException("下载文件不是有效的 APK");
                }
            }

            if (target.exists() && !target.delete()) {
                throw new IOException("无法覆盖旧的安装包");
            }
            if (!temp.renameTo(target)) {
                throw new IOException("保存安装包失败");
            }
            emitProgress(100);
            launchInstaller(target, call);
        } catch (Exception error) {
            if (temp != null && temp.exists()) {
                //noinspection ResultOfMethodCallIgnored
                temp.delete();
            }
            String message = error.getMessage() == null ? error.toString() : error.getMessage();
            fail(call, message);
        } finally {
            if (connection != null) {
                connection.disconnect();
            }
        }
    }

    private void launchInstaller(File file, PluginCall call) {
        Activity activity = getActivity();
        if (activity == null) {
            fail(call, "activity unavailable");
            return;
        }
        activity.runOnUiThread(() -> {
            try {
                Uri uri = FileProvider.getUriForFile(
                    getContext(),
                    getContext().getPackageName() + ".fileprovider",
                    file
                );
                Intent intent = new Intent(Intent.ACTION_VIEW);
                intent.setDataAndType(uri, "application/vnd.android.package-archive");
                intent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION | Intent.FLAG_ACTIVITY_NEW_TASK);
                getContext().startActivity(intent);

                JSObject result = new JSObject();
                result.put("path", file.getAbsolutePath());
                result.put("size", file.length());
                call.resolve(result);
            } catch (Exception error) {
                String message = error.getMessage() == null ? error.toString() : error.getMessage();
                call.reject(message, "INSTALL_FAILED");
            }
        });
    }

    private void emitProgress(int percent) {
        JSObject data = new JSObject();
        data.put("percent", percent);
        notifyListeners("downloadProgress", data);
    }

    private void fail(PluginCall call, String message) {
        Activity activity = getActivity();
        if (activity == null) {
            call.reject(message, "DOWNLOAD_FAILED");
            return;
        }
        activity.runOnUiThread(() -> call.reject(message, "DOWNLOAD_FAILED"));
    }

    private String sanitizeFileName(String candidate) {
        if (candidate == null || candidate.trim().isEmpty()) {
            candidate = "alchemist-arsenal.apk";
        }
        candidate = candidate.replaceAll("[^A-Za-z0-9._-]", "_");
        if (!candidate.toLowerCase(Locale.ROOT).endsWith(".apk")) {
            candidate = candidate + ".apk";
        }
        return candidate;
    }
}
