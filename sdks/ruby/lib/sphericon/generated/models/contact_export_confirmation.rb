# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A recorded confirmation of a channel destination
      class ContactExportConfirmation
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

        # The brand the person agreed to hear from, on a confirmation recorded with its evidence
        def brand
          @backing_store.get("brand")
        end

        def brand=(value)
          @backing_store.set("brand", value)
        end

        # Whether it was given through a link of a Captured message: it then counts only for sends that a Test inbox captures
        def captured
          @backing_store.get("captured")
        end

        def captured=(value)
          @backing_store.set("captured", value)
        end

        # Channel the confirmation applies to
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

        # Address the confirmation applies to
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

        # How the confirmation was obtained
        def provenance
          @backing_store.get("provenance")
        end

        def provenance=(value)
          @backing_store.set("provenance", value)
        end

        # Where the consent was collected, on a confirmation recorded with its evidence
        def source
          @backing_store.get("source")
        end

        def source=(value)
          @backing_store.set("source", value)
        end

        # The consent wording the person was shown, on a confirmation recorded with its evidence
        def wording
          @backing_store.get("wording")
        end

        def wording=(value)
          @backing_store.set("wording", value)
        end

        # Instantiates a new ContactExportConfirmation and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_export_confirmation
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactExportConfirmation.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "brand" => ->(n) { @backing_store.set("brand", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportConfirmationBrand.create_from_discriminator_value(pn) })) },
            "captured" => ->(n) { @backing_store.set("captured", n.get_boolean_value) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_string_value) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "provenance" => ->(n) { @backing_store.set("provenance", n.get_string_value) },
            "source" => ->(n) { @backing_store.set("source", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportConfirmationSource.create_from_discriminator_value(pn) })) },
            "wording" => ->(n) { @backing_store.set("wording", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportConfirmationWording.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("brand", @backing_store.get("brand"))
          writer.write_boolean_value("captured", @backing_store.get("captured"))
          writer.write_string_value("channel", @backing_store.get("channel"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_string_value("destination", @backing_store.get("destination"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("provenance", @backing_store.get("provenance"))
          writer.write_object_value("source", @backing_store.get("source"))
          writer.write_object_value("wording", @backing_store.get("wording"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
