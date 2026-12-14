# Sphericon Ruby SDK

A Ruby client of Sphericon's external API (`/api`), generated from its OpenAPI document with Kiota.
It needs Ruby 3.3 or later.

## Install

In your application's Gemfile, add the checkout as a path dependency and run `bundle install`:

```ruby
gem "sphericon", path: "/absolute/path/to/sdks/ruby"
```

Or build the gem with `gem build sphericon.gemspec` in `sdks/ruby`.

## Connect

Create an API token in the workspace's **Settings → Developers** and keep it on the server. Pass the
instance's HTTPS API URL, including `/api`. Call `resume` to execute a request and read the typed
response:

```ruby
require "sphericon"

client = Sphericon.connect("https://example.com/api", ENV.fetch("SPHERICON_API_TOKEN"))
token = client.auth.me.get.resume
puts token.name
```

Every request carries `Sphericon-Version`, the API version the client was generated against, so an
instance that upgrades does not change what your server is answered.
