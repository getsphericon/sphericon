# Sphericon Go SDK

A Go client of Sphericon's external API (`/api`), generated from its OpenAPI document with ogen in
client-only mode.

## Install

The SDK is not tagged yet; take the module straight from GitHub, at `main` or at a commit:

```sh
go get github.com/getsphericon/sphericon/sdks/go@main
```

To try a local checkout instead, point the module at it with
`go mod edit -replace github.com/getsphericon/sphericon/sdks/go=/absolute/path/to/sdks/go`.

## Connect

Create an API token in the workspace's **Settings → Developers** and keep it on the server. Pass the
instance's HTTPS API URL, including `/api`:

```go
import sphericon "github.com/getsphericon/sphericon/sdks/go"

client, err := sphericon.NewClient("https://example.com/api", os.Getenv("SPHERICON_API_TOKEN"))
if err != nil {
    return err
}
token, err := client.AuthMeGet(ctx)
```

Operations accept a context. Request and response types live in the module's `generated` package;
every method and type, with its doc comment, is in the module's reference on
[pkg.go.dev](https://pkg.go.dev/github.com/getsphericon/sphericon/sdks/go/generated).

Every request carries `Sphericon-Version`, the API version the client was generated against, so an
instance that upgrades does not change what your server is answered. The client sends it through
`http.DefaultClient`, or through the client `sphericon.WithHTTPClient` gives, which it wraps.
