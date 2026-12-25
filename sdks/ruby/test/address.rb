# frozen_string_literal: true

# A client calls the production API unless it is given the address of another instance.
require "sphericon"

def expect_call(client, url)
  called = client.me.to_get_request_information.uri.to_s
  raise "calls #{called}, not #{url}" unless called == url
end

expect_call(Sphericon.connect("token"), "https://api.sphericon.app/me")
expect_call(Sphericon.connect("token", api_url: "https://crm.example.com/api/"), "https://crm.example.com/api/me")
