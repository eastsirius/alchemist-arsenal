package com.eastsirius.arsenal;

import android.app.Activity;
import android.content.Intent;
import android.graphics.Color;
import android.graphics.Typeface;
import android.net.Uri;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.CookieManager;
import android.webkit.PermissionRequest;
import android.webkit.SslErrorHandler;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.TextView;
import android.widget.Toast;

import androidx.activity.result.ActivityResultLauncher;
import androidx.activity.result.contract.ActivityResultContracts;
import androidx.appcompat.app.AppCompatActivity;

import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;

@CapacitorPlugin(name = "FnOSBrowser")
public class FnOSBrowserPlugin extends Plugin {

    private FrameLayout overlay;
    private WebView webView;
    private ValueCallback<Uri[]> fileCallback;
    private ActivityResultLauncher<Intent> filePicker;
    private String startHost;
    private boolean allowSelfSigned;
    private boolean dark;
    private ProgressBar loading;

    @Override
    public void load() {
        Activity activity = getActivity();
        if (activity instanceof AppCompatActivity) {
            filePicker = ((AppCompatActivity) activity).registerForActivityResult(
                new ActivityResultContracts.StartActivityForResult(),
                result -> {
                    if (fileCallback == null) return;
                    Uri[] uris = null;
                    if (result.getResultCode() == Activity.RESULT_OK && result.getData() != null) {
                        Intent data = result.getData();
                        if (data.getClipData() != null) {
                            int count = data.getClipData().getItemCount();
                            uris = new Uri[count];
                            for (int i = 0; i < count; i++) {
                                uris[i] = data.getClipData().getItemAt(i).getUri();
                            }
                        } else if (data.getData() != null) {
                            uris = new Uri[] { data.getData() };
                        }
                    }
                    fileCallback.onReceiveValue(uris);
                    fileCallback = null;
                }
            );
        }
    }

    @PluginMethod
    public void open(PluginCall call) {
        String url = call.getString("url");
        if (url == null || url.isEmpty()) {
            call.reject("url is required");
            return;
        }
        String title = call.getString("title", "");
        allowSelfSigned = Boolean.TRUE.equals(call.getBoolean("allowSelfSigned", false));
        dark = Boolean.TRUE.equals(call.getBoolean("dark", false));
        getActivity().runOnUiThread(() -> show(url, title));
        call.resolve();
    }

    @PluginMethod
    public void close(PluginCall call) {
        getActivity().runOnUiThread(() -> closeInternal(true));
        call.resolve();
    }

    @PluginMethod
    public void goBack(PluginCall call) {
        getActivity().runOnUiThread(() -> {
            JSObject result = new JSObject();
            boolean canGoBack = webView != null && webView.canGoBack();
            if (canGoBack) webView.goBack();
            result.put("canGoBack", canGoBack);
            call.resolve(result);
        });
    }

    @PluginMethod
    public void clearCookies(PluginCall call) {
        String url = call.getString("url");
        if (url == null || url.isEmpty()) {
            call.reject("url is required");
            return;
        }
        CookieManager manager = CookieManager.getInstance();
        String cookies = manager.getCookie(url);
        if (cookies != null) {
            for (String pair : cookies.split(";")) {
                String name = pair.split("=", 2)[0].trim();
                if (!name.isEmpty()) {
                    manager.setCookie(url, name + "=; Max-Age=0; Path=/");
                }
            }
        }
        manager.flush();
        call.resolve();
    }

    private void show(String url, String title) {
        Activity activity = getActivity();
        if (activity == null) return;
        startHost = Uri.parse(url).getHost();
        closeInternal(false);

        int bg = dark ? Color.rgb(18, 16, 9) : Color.rgb(246, 241, 231);
        int surface = dark ? Color.rgb(27, 23, 16) : Color.rgb(255, 253, 249);
        int text = dark ? Color.rgb(242, 234, 219) : Color.rgb(33, 28, 20);
        int muted = dark ? Color.rgb(183, 171, 151) : Color.rgb(107, 98, 83);

        FrameLayout root = new FrameLayout(activity);
        root.setBackgroundColor(bg);

        LinearLayout column = new LinearLayout(activity);
        column.setOrientation(LinearLayout.VERTICAL);
        column.setBackgroundColor(bg);
        column.setPadding(0, 0, 0, navigationBarHeight(activity));

        LinearLayout bar = new LinearLayout(activity);
        bar.setOrientation(LinearLayout.HORIZONTAL);
        bar.setGravity(Gravity.CENTER_VERTICAL);
        int statusBar = statusBarHeight(activity);
        bar.setPadding(dp(12), statusBar + dp(8), dp(8), dp(8));
        bar.setBackgroundColor(surface);
        bar.setElevation(dp(2));

        TextView titleView = new TextView(activity);
        titleView.setText(title == null || title.isEmpty() ? "炼金术士的军火库" : title);
        titleView.setTextColor(text);
        titleView.setTextSize(15);
        titleView.setTypeface(Typeface.DEFAULT_BOLD);
        titleView.setSingleLine(true);
        titleView.setEllipsize(android.text.TextUtils.TruncateAt.END);
        LinearLayout.LayoutParams titleParams = new LinearLayout.LayoutParams(
            0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f
        );
        titleView.setLayoutParams(titleParams);
        bar.addView(titleView);

        TextView reload = new TextView(activity);
        reload.setText("⟳");
        reload.setTextColor(muted);
        reload.setTextSize(20);
        reload.setPadding(dp(12), dp(4), dp(12), dp(4));
        reload.setOnClickListener(view -> {
            if (webView != null) webView.reload();
        });
        bar.addView(reload);

        TextView close = new TextView(activity);
        close.setText("×");
        close.setTextColor(muted);
        close.setTextSize(24);
        close.setPadding(dp(10), 0, dp(10), dp(2));
        close.setOnClickListener(view -> closeInternal(true));
        bar.addView(close);

        column.addView(bar, new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT
        ));

        FrameLayout webContainer = new FrameLayout(activity);
        webContainer.setBackgroundColor(bg);
        column.addView(webContainer, new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f
        ));

        webView = new WebView(activity);
        WebSettings settings = webView.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setDatabaseEnabled(true);
        settings.setAllowFileAccess(false);
        settings.setAllowContentAccess(true);
        settings.setLoadWithOverviewMode(true);
        settings.setUseWideViewPort(true);
        settings.setSupportMultipleWindows(false);
        settings.setJavaScriptCanOpenWindowsAutomatically(true);
        settings.setMediaPlaybackRequiresUserGesture(true);
        settings.setMixedContentMode(WebSettings.MIXED_CONTENT_COMPATIBILITY_MODE);

        CookieManager cookies = CookieManager.getInstance();
        cookies.setAcceptCookie(true);
        cookies.setAcceptThirdPartyCookies(webView, true);

        webView.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                return handleUrl(request.getUrl().toString());
            }

            @Override
            public boolean shouldOverrideUrlLoading(WebView view, String url) {
                return handleUrl(url);
            }

            @Override
            public void onReceivedSslError(WebView view, SslErrorHandler handler, android.net.http.SslError error) {
                if (allowSelfSigned) {
                    handler.proceed();
                } else {
                    handler.cancel();
                    Toast.makeText(getContext(), "证书不受信任，已阻止加载", Toast.LENGTH_LONG).show();
                }
            }

            @Override
            public void onPageFinished(WebView view, String url) {
                if (loading != null) loading.setVisibility(View.GONE);
                CookieManager.getInstance().flush();
                JSObject data = new JSObject();
                data.put("url", url);
                notifyListeners("pageLoaded", data);
            }
        });

        webView.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(
                WebView view,
                ValueCallback<Uri[]> callback,
                FileChooserParams params
            ) {
                if (filePicker == null) return false;
                if (fileCallback != null) fileCallback.onReceiveValue(null);
                fileCallback = callback;

                Intent intent = new Intent(Intent.ACTION_GET_CONTENT);
                intent.addCategory(Intent.CATEGORY_OPENABLE);
                intent.setType("*/*");
                java.util.List<String> mimeTypes = new java.util.ArrayList<>();
                String[] accept = params.getAcceptTypes();
                if (accept != null) {
                    for (String value : accept) {
                        if (value != null && !value.trim().isEmpty()) {
                            mimeTypes.add(value.trim());
                        }
                    }
                }
                if (mimeTypes.size() == 1 && mimeTypes.get(0).contains("/")) {
                    intent.setType(mimeTypes.get(0));
                } else if (!mimeTypes.isEmpty()) {
                    intent.setType("*/*");
                    intent.putExtra(Intent.EXTRA_MIME_TYPES, mimeTypes.toArray(new String[0]));
                }
                if (params.getMode() == FileChooserParams.MODE_OPEN_MULTIPLE) {
                    intent.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true);
                }
                try {
                    filePicker.launch(Intent.createChooser(intent, "选择文件"));
                    return true;
                } catch (Exception error) {
                    fileCallback = null;
                    return false;
                }
            }

            @Override
            public void onPermissionRequest(PermissionRequest request) {
                request.deny();
            }
        });

        webView.setDownloadListener((downloadUrl, userAgent, contentDisposition, mimeType, contentLength) -> {
            if (downloadUrl != null && (downloadUrl.startsWith("http://") || downloadUrl.startsWith("https://"))) {
                openExternal(downloadUrl);
            }
        });

        webContainer.addView(webView, new FrameLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT
        ));

        loading = new ProgressBar(activity);
        FrameLayout.LayoutParams loadingParams = new FrameLayout.LayoutParams(
            dp(36), dp(36), Gravity.CENTER
        );
        webContainer.addView(loading, loadingParams);

        root.addView(column, new FrameLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT
        ));

        ViewGroup content = activity.findViewById(android.R.id.content);
        content.addView(root, new FrameLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT
        ));
        overlay = root;

        webView.loadUrl(url);
    }

    private boolean handleUrl(String url) {
        if (url == null) return true;
        if (url.startsWith("http://") || url.startsWith("https://")) {
            String host = Uri.parse(url).getHost();
            if (host != null && startHost != null && !host.equalsIgnoreCase(startHost)) {
                openExternal(url);
                return true;
            }
            return false;
        }
        try {
            Intent intent = Intent.parseUri(url, Intent.URI_INTENT_SCHEME);
            intent.addCategory(Intent.CATEGORY_BROWSABLE);
            intent.setComponent(null);
            getActivity().startActivity(intent);
        } catch (Exception ignored) {
            /* unsupported scheme */
        }
        return true;
    }

    private void openExternal(String url) {
        try {
            Intent intent = new Intent(Intent.ACTION_VIEW, Uri.parse(url));
            getActivity().startActivity(intent);
        } catch (Exception error) {
            Toast.makeText(getContext(), "无法打开链接", Toast.LENGTH_SHORT).show();
        }
    }

    private void closeInternal(boolean notify) {
        if (fileCallback != null) {
            fileCallback.onReceiveValue(null);
            fileCallback = null;
        }
        if (webView != null) {
            webView.stopLoading();
            webView.loadUrl("about:blank");
            webView.destroy();
            webView = null;
        }
        loading = null;
        if (overlay != null) {
            ViewGroup parent = (ViewGroup) overlay.getParent();
            if (parent != null) parent.removeView(overlay);
            overlay = null;
        }
        CookieManager.getInstance().flush();
        if (notify) {
            notifyListeners("browserClosed", new JSObject());
        }
    }

    @Override
    protected void handleOnDestroy() {
        closeInternal(false);
        super.handleOnDestroy();
    }

    @Override
    protected void handleOnPause() {
        if (webView != null) webView.onPause();
        super.handleOnPause();
    }

    @Override
    protected void handleOnResume() {
        if (webView != null) webView.onResume();
        super.handleOnResume();
    }

    private int dp(int value) {
        return Math.round(value * getContext().getResources().getDisplayMetrics().density);
    }

    private int statusBarHeight(Activity activity) {
        int id = activity.getResources().getIdentifier("status_bar_height", "dimen", "android");
        return id > 0 ? activity.getResources().getDimensionPixelSize(id) : dp(24);
    }

    private int navigationBarHeight(Activity activity) {
        int id = activity.getResources().getIdentifier("navigation_bar_height", "dimen", "android");
        return id > 0 ? activity.getResources().getDimensionPixelSize(id) : 0;
    }
}
