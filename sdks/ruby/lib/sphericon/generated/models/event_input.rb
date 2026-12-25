# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Event payload
      class EventInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Customer Event action. System events and Instance activity actions are reserved.
        def action
          @backing_store.get("action")
        end

        def action=(value)
          @backing_store.set("action", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Generate one ID per Event and reuse it on retries to this intake in the same Workspace.A repeat of an Order Completed also matches by originating system, store and order_id. An Order Refunded with arefund_id also matches that refund within its order, even without a clientEventId. An order is cancelledonce: a further Order Cancelled of it is a repeat, whatever its time. A repeatedfinancial identity must agree on the Order, action, amount, currency, any refund_id and,when both send a products list, the products (a repeat without products agrees with any).An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.Conflicting financial input is refused. Other Events without an ID are recorded individually.
        def client_event_id
          @backing_store.get("clientEventId")
        end

        def client_event_id=(value)
          @backing_store.set("clientEventId", value)
        end

        # Email address associated with the event
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # Event occurrence timestamp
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

        # Event properties. Supply both `order_system` and `order_store` as stable external textidentifiers on order events when the Workspace receives orders from several stores.Forwarded copies of the same order must use the same identifiers. The Workspace'sauthoritative feed, when set for that origin, determines which copies are recorded.
        def properties
          @backing_store.get("properties")
        end

        def properties=(value)
          @backing_store.set("properties", value)
        end

        # Canonical subject identifier
        def subject_id
          @backing_store.get("subjectId")
        end

        def subject_id=(value)
          @backing_store.set("subjectId", value)
        end

        # Instantiates a new EventInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a event_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EventInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "action" => ->(n) { @backing_store.set("action", n.get_string_value) },
            "clientEventId" => ->(n) { @backing_store.set("clientEventId", n.get_object_value(->(pn) { Sphericon::Generated::Models::ClientEventId.create_from_discriminator_value(pn) })) },
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailAddress.create_from_discriminator_value(pn) })) },
            "occurredAt" => ->(n) { @backing_store.set("occurredAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "phone" => ->(n) { @backing_store.set("phone", n.get_object_value(->(pn) { Sphericon::Generated::Models::EventInputPhone.create_from_discriminator_value(pn) })) },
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
          writer.write_object_value("clientEventId", @backing_store.get("clientEventId"))
          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_object_value("occurredAt", @backing_store.get("occurredAt"))
          writer.write_object_value("phone", @backing_store.get("phone"))
          writer.write_object_value("properties", @backing_store.get("properties"))
          writer.write_string_value("subjectId", @backing_store.get("subjectId"))
        end
      end
    end
  end
end
