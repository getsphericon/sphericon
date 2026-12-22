# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./item/with_stream_item_request_builder"

module Sphericon
  module Generated
    module Connections
      module Item
        module ImportStreams
          # Builds and executes requests for operations under #connections#{connectionId}#import-streams
          class ImportStreamsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
            # Gets an item from the Sphericon::Generated.connections.item.importStreams.item collection
            # @param stream_id Stable Import stream identifier declared by the Data source.
            # @return a with_stream_item_request_builder
            def by_stream_id(stream_id)
              raise StandardError, "stream_id cannot be null" if stream_id.nil?

              url_tpl_params = @path_parameters.clone
              url_tpl_params["streamId"] = stream_id
              Sphericon::Generated::Connections::Item::ImportStreams::Item::WithStreamItemRequestBuilder.new(url_tpl_params, @request_adapter)
            end

            # Instantiates a new ImportStreamsRequestBuilder and sets the default values.
            # @param path_parameters Path parameters for the request
            # @param request_adapter The request adapter to use to execute the requests.
            # @return a void
            def initialize(path_parameters, request_adapter)
              super(path_parameters, request_adapter, "{+baseurl}/connections/{connectionId}/import-streams")
            end
          end
        end
      end
    end
  end
end
