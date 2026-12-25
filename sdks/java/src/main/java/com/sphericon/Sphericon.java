package com.sphericon;

import com.microsoft.kiota.authentication.ApiKeyAuthenticationProvider;
import com.microsoft.kiota.authentication.ApiKeyLocation;
import com.microsoft.kiota.http.KiotaClientFactory;
import com.microsoft.kiota.http.OkHttpRequestAdapter;
import com.sphericon.generated.ApiClient;
import com.sphericon.generated.models.ApiVersion;
import java.net.URI;
import java.util.Objects;

public final class Sphericon {
    /** The contract's production server. */
    private static final URI PRODUCTION_URL = URI.create("https://api.sphericon.app");

    private Sphericon() {}

    /** Connects to the external API with a workspace token. */
    public static ApiClient connect(String token) {
        return connect(token, PRODUCTION_URL);
    }

    /** Connects to an instance you host yourself: its API URL, such as https://crm.example.com/api. */
    public static ApiClient connect(String token, URI apiUrl) {
        String host = Objects.requireNonNull(apiUrl.getHost(), "An absolute API URL is required");
        var auth = new ApiKeyAuthenticationProvider("Bearer " + token, "Authorization", ApiKeyLocation.HEADER, host);
        // The API version this SDK was generated against, the contract's latest: sent on every request.
        ApiVersion[] versions = ApiVersion.values();
        String version = versions[versions.length - 1].getValue();
        var http = KiotaClientFactory.create()
                .addInterceptor(chain -> chain.proceed(chain.request().newBuilder().header("Sphericon-Version", version).build()))
                .build();
        var adapter = new OkHttpRequestAdapter(auth, null, null, http);
        adapter.setBaseUrl(apiUrl.toString().replaceFirst("/$", ""));
        return new ApiClient(adapter, null);
    }
}
