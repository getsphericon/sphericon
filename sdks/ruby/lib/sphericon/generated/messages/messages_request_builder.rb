# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./item/messages_item_request_builder"

module Sphericon
  module Generated
    module Messages
      # Builds and executes requests for operations under #messages
      class MessagesRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # Gets an item from the Sphericon::Generated.messages.item collection
        # @param id Unique identifier
        # @return a messages_item_request_builder
        def by_id(id)
          raise StandardError, "id cannot be null" if id.nil?

          url_tpl_params = @path_parameters.clone
          url_tpl_params["id"] = id
          Sphericon::Generated::Messages::Item::MessagesItemRequestBuilder.new(url_tpl_params, @request_adapter)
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
