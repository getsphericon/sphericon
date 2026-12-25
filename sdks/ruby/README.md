# Sphericon Ruby SDK

A Ruby client of Sphericon's external API (`/api`), generated from its OpenAPI document with Kiota.
It needs Ruby 3.3 or later.

## Install

The gem is not on RubyGems yet; in your application's Gemfile, take it straight from GitHub and run
`bundle install`:

```ruby
gem "sphericon", git: "https://github.com/getsphericon/sphericon.git", glob: "sdks/ruby/*.gemspec"
```

Add `ref: "<commit>"` to pin a commit. A local checkout works as a path dependency,
`gem "sphericon", path: "/absolute/path/to/sdks/ruby"`, and `gem build sphericon.gemspec` in
`sdks/ruby` builds the gem.

## Connect

Create an API token in the workspace's **Settings → Developers** and keep it on the server. Call
`resume` to execute a request and read the typed response:

```ruby
require "sphericon"

client = Sphericon.connect(ENV.fetch("SPHERICON_API_TOKEN"))
token = client.me.get.resume
puts token.name
```

The client calls `https://api.sphericon.app`. **If you host Sphericon yourself, give it your
instance's HTTPS API URL**: `/api` on the app's address, or the root of the API's own host if it has
one. Without it your requests, with the data in them, go to `api.sphericon.app`:

```ruby
client = Sphericon.connect(token, api_url: "https://crm.example.com/api")
```

Every request carries `Sphericon-Version`, the API version the client was generated against, so an
instance that upgrades does not change what your server is answered.
