# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "./import/import_request_builder"
require_relative "./sync_runs/sync_runs_request_builder"

module Sphericon
  module Generated
    module Connections
      module Item
        module ImportStreams
          module Item
            # Builds and executes requests for operations under #connections#{connectionId}#import-streams#{streamId}
            class WithStreamItemRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
              # The import property
              def import
                Sphericon::Generated::Connections::Item::ImportStreams::Item::Import::ImportRequestBuilder.new(@path_parameters, @request_adapter)
              end

              # The syncRuns property
              def sync_runs
                Sphericon::Generated::Connections::Item::ImportStreams::Item::SyncRuns::SyncRunsRequestBuilder.new(@path_parameters, @request_adapter)
              end

              # Instantiates a new WithStreamItemRequestBuilder and sets the default values.
              # @param path_parameters Path parameters for the request
              # @param request_adapter The request adapter to use to execute the requests.
              # @return a void
              def initialize(path_parameters, request_adapter)
                super(path_parameters, request_adapter, "{+baseurl}/connections/{connectionId}/import-streams/{streamId}")
              end
            end
          end
        end
      end
    end
  end
end
