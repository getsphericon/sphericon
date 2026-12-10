# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A suppression of a channel destination
      class ContactExportSuppression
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

        # Channel the suppression applies to
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # Address the suppression applies to
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # When the suppression was lifted; null while it is active
        def lifted_at
          @backing_store.get("liftedAt")
        end

        def lifted_at=(value)
          @backing_store.set("liftedAt", value)
        end

        # Why the destination is suppressed
        def reason
          @backing_store.get("reason")
        end

        def reason=(value)
          @backing_store.set("reason", value)
        end

        # Instantiates a new ContactExportSuppression and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_export_suppression
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactExportSuppression.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_string_value) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "liftedAt" => ->(n) { @backing_store.set("liftedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "reason" => ->(n) { @backing_store.set("reason", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("channel", @backing_store.get("channel"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_string_value("destination", @backing_store.get("destination"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_object_value("liftedAt", @backing_store.get("liftedAt"))
          writer.write_string_value("reason", @backing_store.get("reason"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
