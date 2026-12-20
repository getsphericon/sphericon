# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./item/with_message_item_request_builder"

module Sphericon
  module Generated
    module Messages
      # Builds and executes requests for operations under #messages
      class MessagesRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.messages.item collection
        # @param message_id Unique identifier
        # @return a with_message_item_request_builder
        def by_message_id(message_id)
          raise StandardError, "message_id cannot be null" if message_id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["messageId"] = message_id
          Sphericon::Generated::Messages::Item::WithMessageItemRequestBuilder.new(url_tpl_params, @request_adapter)
        end

        # Instantiates a new MessagesRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/messages")
        end
      end
    end
  end
end
