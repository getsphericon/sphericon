package com.sphericon;

import com.microsoft.kiota.authentication.ApiKeyAuthenticationProvider;
import com.microsoft.kiota.authentication.ApiKeyLocation;
import com.microsoft.kiota.http.OkHttpRequestAdapter;
import com.sphericon.generated.ApiClient;
import java.net.URI;
import java.util.Objects;

public final class Sphericon {
    private Sphericon() {}

    public static ApiClient connect(URI apiUrl, String token) {
        String host = Objects.requireNonNull(apiUrl.getHost(), "An absolute API URL is required");
        var auth = new ApiKeyAuthenticationProvider("Bearer " + token, "Authorization", ApiKeyLocation.HEADER, host);
        var adapter = new OkHttpRequestAdapter(auth);
        adapter.setBaseUrl(apiUrl.toString());
        return new ApiClient(adapter, null);
    }
}
