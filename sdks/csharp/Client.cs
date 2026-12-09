using System;
using Microsoft.Kiota.Abstractions.Authentication;
using Microsoft.Kiota.Http.HttpClientLibrary;
using Sphericon.Generated;

namespace Sphericon;

public static class Client
{
    public static ApiClient Connect(Uri apiUrl, string token)
    {
        var auth = new ApiKeyAuthenticationProvider(
            $"Bearer {token}", "Authorization", ApiKeyAuthenticationProvider.KeyLocation.Header, apiUrl.Host);
        var adapter = new HttpClientRequestAdapter(auth) { BaseUrl = apiUrl.AbsoluteUri.TrimEnd('/') };
        return new ApiClient(adapter);
    }
}
