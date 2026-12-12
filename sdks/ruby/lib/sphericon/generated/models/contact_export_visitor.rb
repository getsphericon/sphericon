# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An anonymous device (visitor) bound to the contact
      class ContactExportVisitor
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

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # When the visitor was last seen
        def last_seen_at
          @backing_store.get("lastSeenAt")
        end

        def last_seen_at=(value)
          @backing_store.set("lastSeenAt", value)
        end

        # Whose id it is: the tracker's or a customer data platform's
        def namespace
          @backing_store.get("namespace")
        end

        def namespace=(value)
          @backing_store.set("namespace", value)
        end

        # The visitor id the tracker or the platform assigned
        def visitor_id
          @backing_store.get("visitorId")
        end

        def visitor_id=(value)
          @backing_store.set("visitorId", value)
        end

        # Instantiates a new ContactExportVisitor and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_export_visitor
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactExportVisitor.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "lastSeenAt" => ->(n) { @backing_store.set("lastSeenAt", n.get_date_time_value) },
            "namespace" => ->(n) { @backing_store.set("namespace", n.get_enum_value(Sphericon::Generated::Models::ContactExportVisitorNamespace)) },
            "visitorId" => ->(n) { @backing_store.set("visitorId", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_date_time_value("lastSeenAt", @backing_store.get("lastSeenAt"))
          writer.write_enum_value("namespace", @backing_store.get("namespace"))
          writer.write_string_value("visitorId", @backing_store.get("visitorId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
