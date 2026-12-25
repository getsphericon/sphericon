#:project ../Sphericon.csproj

// A client calls the production API unless it is given the address of another instance.
ExpectCall(Sphericon.Client.Connect("token"), "https://api.sphericon.app/me");
ExpectCall(Sphericon.Client.Connect("token", new Uri("https://crm.example.com/api/")), "https://crm.example.com/api/me");

static void ExpectCall(Sphericon.Generated.ApiClient client, string url)
{
    var called = client.Me.ToGetRequestInformation().URI.AbsoluteUri;
    if (called != url) throw new Exception($"calls {called}, not {url}");
}
