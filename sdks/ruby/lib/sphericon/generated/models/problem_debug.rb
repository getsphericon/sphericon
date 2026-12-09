# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # What a development server adds to a 500 so the page can show the fault; a productionInstance never sends it
      class ProblemDebug
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The error that failed the request, or the panic value
        def error
          @backing_store.get("error")
        end

        def error=(value)
          @backing_store.set("error", value)
        end

        # The HTTP method of the failed request
        def method
          @backing_store.get("method")
        end

        def method=(value)
          @backing_store.set("method", value)
        end

        # The path of the failed request
        def path
          @backing_store.get("path")
        end

        def path=(value)
          @backing_store.set("path", value)
        end

        # The request id the server log carries for this request
        def request_id
          @backing_store.get("requestId")
        end

        def request_id=(value)
          @backing_store.set("requestId", value)
        end

        # The goroutine stack of a panic; absent for an error a handler returned
        def stack
          @backing_store.get("stack")
        end

        def stack=(value)
          @backing_store.set("stack", value)
        end

        # Instantiates a new ProblemDebug and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a problem_debug
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ProblemDebug.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "error" => ->(n) { @backing_store.set("error", n.get_string_value) },
            "method" => ->(n) { @backing_store.set("method", n.get_string_value) },
            "path" => ->(n) { @backing_store.set("path", n.get_string_value) },
            "requestId" => ->(n) { @backing_store.set("requestId", n.get_string_value) },
            "stack" => ->(n) { @backing_store.set("stack", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("error", @backing_store.get("error"))
          writer.write_string_value("method", @backing_store.get("method"))
          writer.write_string_value("path", @backing_store.get("path"))
          writer.write_string_value("requestId", @backing_store.get("requestId"))
          writer.write_string_value("stack", @backing_store.get("stack"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
