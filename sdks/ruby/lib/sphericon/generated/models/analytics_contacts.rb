# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Contacts of the Workspace
      class AnalyticsContacts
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

        # Contacts created in the period
        def created
          @backing_store.get("created")
        end

        def created=(value)
          @backing_store.set("created", value)
        end

        # Contacts created in the period before
        def previous_created
          @backing_store.get("previousCreated")
        end

        def previous_created=(value)
          @backing_store.set("previousCreated", value)
        end

        # All Contacts now
        def total
          @backing_store.get("total")
        end

        def total=(value)
          @backing_store.set("total", value)
        end

        # Instantiates a new AnalyticsContacts and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a analytics_contacts
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AnalyticsContacts.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "created" => ->(n) { @backing_store.set("created", n.get_number_value) },
            "previousCreated" => ->(n) { @backing_store.set("previousCreated", n.get_number_value) },
            "total" => ->(n) { @backing_store.set("total", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("created", @backing_store.get("created"))
          writer.write_number_value("previousCreated", @backing_store.get("previousCreated"))
          writer.write_number_value("total", @backing_store.get("total"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
