# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The data of a customer's own Event, whose `type` is its action
      class CustomerEventWebhookData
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

        # The Contact the Event resolved to; null for an anonymous Event
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # The email property
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # The phone property
        def phone
          @backing_store.get("phone")
        end

        def phone=(value)
          @backing_store.set("phone", value)
        end

        # The Event's properties, as they were sent
        def properties
          @backing_store.get("properties")
        end

        def properties=(value)
          @backing_store.set("properties", value)
        end

        # The subject id the Event named
        def subject_id
          @backing_store.get("subjectId")
        end

        def subject_id=(value)
          @backing_store.set("subjectId", value)
        end

        # The anonymous device the Event came from
        def visitor_id
          @backing_store.get("visitorId")
        end

        def visitor_id=(value)
          @backing_store.set("visitorId", value)
        end

        # The namespace of that visitor id; null when the Event has no visitor
        def visitor_namespace
          @backing_store.get("visitorNamespace")
        end

        def visitor_namespace=(value)
          @backing_store.set("visitorNamespace", value)
        end

        # Instantiates a new CustomerEventWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a customer_event_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CustomerEventWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::CustomerEventWebhookDataEmail.create_from_discriminator_value(pn) })) },
            "phone" => ->(n) { @backing_store.set("phone", n.get_object_value(->(pn) { Sphericon::Generated::Models::CustomerEventWebhookDataPhone.create_from_discriminator_value(pn) })) },
            "properties" => ->(n) { @backing_store.set("properties", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "subjectId" => ->(n) { @backing_store.set("subjectId", n.get_object_value(->(pn) { Sphericon::Generated::Models::CustomerEventWebhookDataSubjectId.create_from_discriminator_value(pn) })) },
            "visitorId" => ->(n) { @backing_store.set("visitorId", n.get_object_value(->(pn) { Sphericon::Generated::Models::CustomerEventWebhookDataVisitorId.create_from_discriminator_value(pn) })) },
            "visitorNamespace" => ->(n) { @backing_store.set("visitorNamespace", n.get_object_value(->(pn) { Sphericon::Generated::Models::CustomerEventWebhookDataVisitorNamespace.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("contactId", @backing_store.get("contactId"))
          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_object_value("phone", @backing_store.get("phone"))
          writer.write_object_value("properties", @backing_store.get("properties"))
          writer.write_object_value("subjectId", @backing_store.get("subjectId"))
          writer.write_object_value("visitorId", @backing_store.get("visitorId"))
          writer.write_object_value("visitorNamespace", @backing_store.get("visitorNamespace"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
