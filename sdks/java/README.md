# Sphericon Java SDK

A Java client of Sphericon's external API (`/api`), generated from its OpenAPI document with Kiota.
It targets Java 17.

## Install

The library is not on Maven Central yet, and Maven does not build a dependency from a Git
repository. Clone the SDK's directory alone and install it into your local Maven repository:

```sh
git clone --depth 1 --filter=blob:none --sparse https://github.com/getsphericon/sphericon.git
git -C sphericon sparse-checkout set sdks/java
mvn -f sphericon/sdks/java/pom.xml install
```

Then add `com.sphericon:sphericon-sdk:0.1.0` as a Maven dependency of your application.

## Connect

Create an API token in the workspace's **Settings → Developers** and keep it on the server:

```java
import com.sphericon.Sphericon;

var client = Sphericon.connect(System.getenv("SPHERICON_API_TOKEN"));
var token = client.me().get();
```

The client calls `https://api.sphericon.app`. **If you host Sphericon yourself, give it your
instance's HTTPS API URL**: `/api` on the app's address, or the root of the API's own host if it has
one. Without it your requests, with the data in them, go to `api.sphericon.app`:

```java
import java.net.URI;

var client = Sphericon.connect(token, URI.create("https://crm.example.com/api"));
```

Every request carries `Sphericon-Version`, the API version the client was generated against, so an
instance that upgrades does not change what your server is answered.
