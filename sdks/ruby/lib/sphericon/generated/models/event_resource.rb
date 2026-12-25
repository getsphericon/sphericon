# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One Event of the Event log: what happened, to whom and when. What happened never changes. An anonymous Event is linked to its Contact once the person is identified, and an Erasure of the Contact deletes the Event or, for most System events, keeps it without the Contact, the addresses, the references and the personal properties. A Connection records a store's order as the order Events too: `Order Completed`, `Order Updated` for a change of the purchase, `Order Refunded` for each refund and `Order Cancelled`.
      class EventResource
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Event action: a System event (`SystemEventAction`), an Instance activity Event (`InstanceActivityAction`), or the customer's own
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

        # The Automation the Event is about: an Enrollment's, or the one whose message it is about; null on every other Event, and once the Contact is erased
        def automation_id
          @backing_store.get("automationId")
        end

        def automation_id=(value)
          @backing_store.set("automationId", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The Broadcast whose message the Event is about; null on every other Event, and once the Contact is erased
        def broadcast_id
          @backing_store.get("broadcastId")
        end

        def broadcast_id=(value)
          @backing_store.set("broadcastId", value)
        end

        # The Channel of a System event; null on every other Event, on a System event about no Channel, and on one whose Channel an Erasure cleared
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The Contact the Event is linked to; null for an anonymous Event, and once the Contact is erased
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # When the Event was recorded
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # The email address the Event arrived with; null when it had none, and once the Contact is erased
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

        # Whether the open or click was made by software, such as a link scanner, and not by the person. False on every other Event
        def machine
          @backing_store.get("machine")
        end

        def machine=(value)
          @backing_store.set("machine", value)
        end

        # When the Event happened: the time the source gave, or when it was published if it gave none
        def occurred_at
          @backing_store.get("occurredAt")
        end

        def occurred_at=(value)
          @backing_store.set("occurredAt", value)
        end

        # The phone number the Event arrived with, as it was sent; null when it had none, and once the Contact is erased
        def phone
          @backing_store.get("phone")
        end

        def phone=(value)
          @backing_store.set("phone", value)
        end

        # The Event's properties; null when it has none. A number of more than 15 digits is rounded
        def properties
          @backing_store.get("properties")
        end

        def properties=(value)
          @backing_store.set("properties", value)
        end

        # The subject identifier the Event arrived with; empty when it had none, and once the Contact is erased
        def subject_id
          @backing_store.get("subjectId")
        end

        def subject_id=(value)
          @backing_store.set("subjectId", value)
        end

        # Instantiates a new EventResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a event_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EventResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "action" => ->(n) { @backing_store.set("action", n.get_string_value) },
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "broadcastId" => ->(n) { @backing_store.set("broadcastId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::ChannelStateChannel)) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::EventResourceEmail.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "machine" => ->(n) { @backing_store.set("machine", n.get_boolean_value) },
            "occurredAt" => ->(n) { @backing_store.set("occurredAt", n.get_date_time_value) },
            "phone" => ->(n) { @backing_store.set("phone", n.get_object_value(->(pn) { Sphericon::Generated::Models::EventResourcePhone.create_from_discriminator_value(pn) })) },
            "properties" => ->(n) { @backing_store.set("properties", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "subjectId" => ->(n) { @backing_store.set("subjectId", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("action", @backing_store.get("action"))
          writer.write_object_value("automationId", @backing_store.get("automationId"))
          writer.write_object_value("broadcastId", @backing_store.get("broadcastId"))
          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_object_value("contactId", @backing_store.get("contactId"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_boolean_value("machine", @backing_store.get("machine"))
          writer.write_date_time_value("occurredAt", @backing_store.get("occurredAt"))
          writer.write_object_value("phone", @backing_store.get("phone"))
          writer.write_object_value("properties", @backing_store.get("properties"))
          writer.write_string_value("subjectId", @backing_store.get("subjectId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
