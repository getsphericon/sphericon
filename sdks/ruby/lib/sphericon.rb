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

  # The contract's production server.
  PRODUCTION_URL = "https://api.sphericon.app"
  private_constant :PRODUCTION_URL

  # api_url is the API URL of an instance you host yourself, such as https://crm.example.com/api.
  def self.connect(token, api_url: PRODUCTION_URL)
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
