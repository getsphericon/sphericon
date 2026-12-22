# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A safe reason of a failed read: it carries no text of the Provider.
      class SyncRunError
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # What to do about a failure: try again, authorize the Connection again, or wait.
        def action
          @backing_store.get("action")
        end

        def action=(value)
          @backing_store.set("action", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Why a read of a Sync run failed, from the app's own closed set.
        def code
          @backing_store.get("code")
        end

        def code=(value)
          @backing_store.set("code", value)
        end

        # Instantiates a new SyncRunError and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sync_run_error
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SyncRunError.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "action" => ->(n) { @backing_store.set("action", n.get_enum_value(Sphericon::Generated::Models::SyncRunAction)) },
            "code" => ->(n) { @backing_store.set("code", n.get_enum_value(Sphericon::Generated::Models::SyncRunErrorCode)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("action", @backing_store.get("action"))
          writer.write_enum_value("code", @backing_store.get("code"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
