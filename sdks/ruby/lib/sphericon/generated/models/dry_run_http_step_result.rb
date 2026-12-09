# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The body rendered for a Contact, or the kind of error that stopped it. Nothing is called.
      class DryRunHttpStepResult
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

        # The rendered, valid JSON body. Absent when errorKind is set.
        def body
          @backing_store.get("body")
        end

        def body=(value)
          @backing_store.set("body", value)
        end

        # Human-readable detail of the error
        def detail
          @backing_store.get("detail")
        end

        def detail=(value)
          @backing_store.set("detail", value)
        end

        # Why the body could not be rendered
        def error_kind
          @backing_store.get("errorKind")
        end

        def error_kind=(value)
          @backing_store.set("errorKind", value)
        end

        # Instantiates a new DryRunHttpStepResult and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a dry_run_http_step_result
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          DryRunHttpStepResult.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "body" => ->(n) { @backing_store.set("body", n.get_string_value) },
            "detail" => ->(n) { @backing_store.set("detail", n.get_string_value) },
            "errorKind" => ->(n) { @backing_store.set("errorKind", n.get_enum_value(Sphericon::Generated::Models::AutomationHttpErrorKind)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("body", @backing_store.get("body"))
          writer.write_string_value("detail", @backing_store.get("detail"))
          writer.write_enum_value("errorKind", @backing_store.get("errorKind"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
