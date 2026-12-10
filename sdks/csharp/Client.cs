using System;
using System.Linq;
using System.Reflection;
using System.Runtime.Serialization;
using Microsoft.Kiota.Abstractions.Authentication;
using Microsoft.Kiota.Http.HttpClientLibrary;
using Sphericon.Generated;
using Sphericon.Generated.Models;

namespace Sphericon;

public static class Client
{
    public static ApiClient Connect(Uri apiUrl, string token)
    {
        var auth = new ApiKeyAuthenticationProvider(
            $"Bearer {token}", "Authorization", ApiKeyAuthenticationProvider.KeyLocation.Header, apiUrl.Host);
        // The API version this SDK was generated against, the contract's latest: sent on every request.
        var http = KiotaClientFactory.Create();
        http.DefaultRequestHeaders.Add("Sphericon-Version", Version);
        var adapter = new HttpClientRequestAdapter(auth, httpClient: http) { BaseUrl = apiUrl.AbsoluteUri.TrimEnd('/') };
        return new ApiClient(adapter);
    }

    private static string Version { get; } = typeof(ApiVersion).GetField(Enum.GetNames(typeof(ApiVersion)).Last())!
        .GetCustomAttribute<EnumMemberAttribute>()!.Value!;
}
