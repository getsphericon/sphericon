# Sphericon C# SDK

A .NET client of Sphericon's external API (`/api`), generated from its OpenAPI document with Kiota.
The library targets .NET Standard 2.1.

## Install

Add a project reference:

```sh
dotnet add reference /absolute/path/to/sdks/csharp/Sphericon.csproj
```

Or run `dotnet pack` in `sdks/csharp` to build a NuGet package.

## Connect

Create an API token in the workspace's **Settings → Developers** and keep it on the server. Pass the
instance's HTTPS API URL, including `/api`:

```csharp
var client = Sphericon.Client.Connect(new Uri("https://example.com/api"),
    Environment.GetEnvironmentVariable("SPHERICON_API_TOKEN")!);
var token = await client.Auth.Me.GetAsync();
```

Every request carries `Sphericon-Version`, the API version the client was generated against, so an
instance that upgrades does not change what your server is answered.
