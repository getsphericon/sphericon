# frozen_string_literal: true

require "uri"
require "microsoft_kiota_faraday"
require_relative "sphericon/generated/api_client"

module Sphericon
  class WorkspaceToken
    include MicrosoftKiotaAbstractions::AccessTokenProvider

    def initialize(origin, token)
      @origin = origin
      @token = token
    end

    def get_authorization_token(uri, _additional_properties = {})
      Fiber.new do
        raise ArgumentError, "Request targets a different instance" unless uri.origin == @origin

        @token
      end
    end
  end
  private_constant :WorkspaceToken

  def self.connect(api_url, token)
    uri = URI.parse(api_url)
    raise ArgumentError, "An absolute HTTP(S) API URL is required" unless uri.is_a?(URI::HTTP) && uri.host

    credentials = WorkspaceToken.new(uri.origin, token)
    auth = MicrosoftKiotaAbstractions::BaseBearerTokenAuthenticationProvider.new(credentials)
    # The API version this SDK was generated against, the contract's latest: sent on every request.
    http = MicrosoftKiotaFaraday::KiotaClientFactory.get_default_http_client
    http.headers["Sphericon-Version"] = Generated::Models::ApiVersion.values.last
    adapter = MicrosoftKiotaFaraday::FaradayRequestAdapter.new(
      auth,
      MicrosoftKiotaAbstractions::ParseNodeFactoryRegistry.default_instance,
      MicrosoftKiotaAbstractions::SerializationWriterFactoryRegistry.default_instance,
      http
    )
    adapter.set_base_url(api_url.delete_suffix("/"))
    Generated::ApiClient.new(adapter)
  end
end
