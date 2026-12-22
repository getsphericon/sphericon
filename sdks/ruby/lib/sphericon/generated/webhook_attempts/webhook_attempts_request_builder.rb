# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./item/with_webhook_attempt_item_request_builder"

module Sphericon
  module Generated
    module WebhookAttempts
      # Builds and executes requests for operations under #webhook-attempts
      class WebhookAttemptsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.webhookAttempts.item collection
        # @param webhook_attempt_id Unique identifier
        # @return a with_webhook_attempt_item_request_builder
        def by_webhook_attempt_id(webhook_attempt_id)
          raise StandardError, "webhook_attempt_id cannot be null" if webhook_attempt_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["webhookAttemptId"] = webhook_attempt_id
          Sphericon::Generated::WebhookAttempts::Item::WithWebhookAttemptItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new WebhookAttemptsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/webhook-attempts")
        end
      end
    end
  end
end
