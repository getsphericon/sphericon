# Sphericon Java SDK

A Java client of Sphericon's external API (`/api`), generated from its OpenAPI document with Kiota.
It targets Java 17.

## Install

Run `mvn install` in `sdks/java`, then add `com.sphericon:sphericon-sdk:0.1.0` as a Maven dependency
of your application.

## Connect

Create an API token in the workspace's **Settings → Developers** and keep it on the server. Pass the
instance's HTTPS API URL, including `/api`:

```java
import com.sphericon.Sphericon;
import java.net.URI;

var client = Sphericon.connect(URI.create("https://example.com/api"), System.getenv("SPHERICON_API_TOKEN"));
var token = client.auth().me().get();
```

Every request carries `Sphericon-Version`, the API version the client was generated against, so an
instance that upgrades does not change what your server is answered.
