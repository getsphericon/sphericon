# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An event tracked for the contact or its visitors
      class ContactExportEvent
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Event action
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

        # Whether the event was loaded as history rather than tracked live
        def backfill
          @backing_store.get("backfill")
        end

        def backfill=(value)
          @backing_store.set("backfill", value)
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

        # Email address associated with the event
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # When the event happened: the time the source gave, or when it was published if it gave none
        def occurred_at
          @backing_store.get("occurredAt")
        end

        def occurred_at=(value)
          @backing_store.set("occurredAt", value)
        end

        # Phone number associated with the event
        def phone
          @backing_store.get("phone")
        end

        def phone=(value)
          @backing_store.set("phone", value)
        end

        # Event properties
        def properties
          @backing_store.get("properties")
        end

        def properties=(value)
          @backing_store.set("properties", value)
        end

        # Source identifier
        def source_id
          @backing_store.get("sourceId")
        end

        def source_id=(value)
          @backing_store.set("sourceId", value)
        end

        # Canonical subject identifier
        def subject_id
          @backing_store.get("subjectId")
        end

        def subject_id=(value)
          @backing_store.set("subjectId", value)
        end

        # Visitor id the event was tracked under
        def visitor_id
          @backing_store.get("visitorId")
        end

        def visitor_id=(value)
          @backing_store.set("visitorId", value)
        end

        # The namespace of that visitor id; null when the event has no visitor
        def visitor_namespace
          @backing_store.get("visitorNamespace")
        end

        def visitor_namespace=(value)
          @backing_store.set("visitorNamespace", value)
        end

        # Instantiates a new ContactExportEvent and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_export_event
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactExportEvent.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "action" => ->(n) { @backing_store.set("action", n.get_string_value) },
            "backfill" => ->(n) { @backing_store.set("backfill", n.get_boolean_value) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportEventEmail.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "occurredAt" => ->(n) { @backing_store.set("occurredAt", n.get_date_time_value) },
            "phone" => ->(n) { @backing_store.set("phone", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportEventPhone.create_from_discriminator_value(pn) })) },
            "properties" => ->(n) { @backing_store.set("properties", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "sourceId" => ->(n) { @backing_store.set("sourceId", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportEventSourceId.create_from_discriminator_value(pn) })) },
            "subjectId" => ->(n) { @backing_store.set("subjectId", n.get_string_value) },
            "visitorId" => ->(n) { @backing_store.set("visitorId", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportEventVisitorId.create_from_discriminator_value(pn) })) },
            "visitorNamespace" => ->(n) { @backing_store.set("visitorNamespace", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportEventVisitorNamespace.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("action", @backing_store.get("action"))
          writer.write_boolean_value("backfill", @backing_store.get("backfill"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_date_time_value("occurredAt", @backing_store.get("occurredAt"))
          writer.write_object_value("phone", @backing_store.get("phone"))
          writer.write_object_value("properties", @backing_store.get("properties"))
          writer.write_object_value("sourceId", @backing_store.get("sourceId"))
          writer.write_string_value("subjectId", @backing_store.get("subjectId"))
          writer.write_object_value("visitorId", @backing_store.get("visitorId"))
          writer.write_object_value("visitorNamespace", @backing_store.get("visitorNamespace"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
