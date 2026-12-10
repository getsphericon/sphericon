# Server SDKs

Each client calls the external API with a workspace API token from **Settings → Developers**.
Pass the instance's HTTPS API URL, including `/api`, and keep the token on the server.
The examples read the token from `SPHERICON_API_TOKEN`.

Every request carries `Sphericon-Version`, the API version the SDK was generated against (the
latest of the contract's `ApiVersion` enum), so a client is answered at that version whatever the
instance's current one is (ADR 0222). The Go client sends it through `http.DefaultClient` or the
client `sphericon.WithHTTPClient` gives, which it wraps; PHP's `Client::connect` takes Guzzle options.

## Go

The Go module is `github.com/getsphericon/sphericon/sdks/go`. To try a checkout from another Go
module, use `go mod edit -replace github.com/getsphericon/sphericon/sdks/go=/absolute/path/to/sdks/go`,
then `go get github.com/getsphericon/sphericon/sdks/go`.

```go
import sphericon "github.com/getsphericon/sphericon/sdks/go"

client, err := sphericon.NewClient("https://example.com/api", os.Getenv("SPHERICON_API_TOKEN"))
if err != nil {
    return err
}
token, err := client.AuthMeGet(ctx)
```

Operations accept a context. Request and response types live in the module's `generated` package.

## Java

Run `mvn install` in `sdks/java`, then add `com.sphericon:sphericon-sdk:0.1.0` as a Maven
dependency in your application. The client targets Java 17.

```java
import com.sphericon.Sphericon;
import java.net.URI;

var client = Sphericon.connect(URI.create("https://example.com/api"), System.getenv("SPHERICON_API_TOKEN"));
var token = client.auth().me().get();
```

## C#

Add a project reference with `dotnet add reference /absolute/path/to/sdks/csharp/Sphericon.csproj`.
The library targets .NET Standard 2.1. Use `dotnet pack` in its directory to build a NuGet package.

```csharp
var client = Sphericon.Client.Connect(new Uri("https://example.com/api"),
    Environment.GetEnvironmentVariable("SPHERICON_API_TOKEN")!);
var token = await client.Auth.Me.GetAsync();
```

## Python

Install the package with `pip install /absolute/path/to/sdks/python`. The asynchronous context manager
closes the HTTP client when the block ends.

```python
import asyncio
import os

from sphericon import connect

async def main():
    async with connect("https://example.com/api", os.environ["SPHERICON_API_TOKEN"]) as client:
        token = await client.auth.me.get()
        print(token.name)

asyncio.run(main())
```

## PHP

In the consuming Composer project, run:

```sh
composer config repositories.sphericon path /absolute/path/to/sdks/php
composer require 'sphericon/sdk:@dev'
```

`contacts()` fetches pages as you iterate. Updating a contact requires its current revision.
An omitted field keeps its value and an explicit null clears it. Other resources are available
through `$client->api`.

```php
use Sphericon\Client;
use Sphericon\Generated\Models\UpdateContactInput;

$client = Client::connect('https://example.com/api', getenv('SPHERICON_API_TOKEN'));
foreach ($client->contacts() as $contact) {
    echo $contact->getId(), PHP_EOL;
}

$contact = $client->api->contacts()->byContactId($id)->get()->wait();
$change = new UpdateContactInput();
$change->setFirstName(null);
$updated = $client->updateContact($id, $change, '"' . $contact->getRevision() . '"');
```

## Ruby

Use Ruby 3.3 or later. In your application's Gemfile, add the checkout as a path dependency and
run `bundle install`.

```ruby
gem "sphericon", path: "/absolute/path/to/sdks/ruby"
```

Call `resume` to execute the request and read the typed response.

```ruby
require "sphericon"

client = Sphericon.connect("https://example.com/api", ENV.fetch("SPHERICON_API_TOKEN"))
token = client.auth.me.get.resume
puts token.name
```

Build the gem with `gem build sphericon.gemspec` in `sdks/ruby`.

## Regeneration

Run `mise run generate:sdks` from the repository root after updating the external OpenAPI
document. The full `mise run generate` includes this step. Go uses ogen in client-only mode.
Kiota generates Java, C#, Python, PHP and Ruby. Its backing store preserves the distinction between
an omitted property and one explicitly set to null. Run `mise run test:sdks` to check the packages.
