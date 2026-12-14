# Sphericon C# SDK

A .NET client of Sphericon's external API (`/api`), generated from its OpenAPI document with Kiota.
The library targets .NET Standard 2.1.

## Install

The package is not on NuGet yet, and NuGet does not install from a Git repository. Clone the SDK's
directory alone:

```sh
git clone --depth 1 --filter=blob:none --sparse https://github.com/getsphericon/sphericon.git
git -C sphericon sparse-checkout set sdks/csharp
```

Then add a project reference to it from your project:

```sh
dotnet add reference /absolute/path/to/sphericon/sdks/csharp/Sphericon.csproj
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
