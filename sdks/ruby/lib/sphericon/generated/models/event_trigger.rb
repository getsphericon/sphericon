# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Trigger that enrolls a Contact on an Event (ADR 0133): its action, and an optional filter onthat Event's own properties, so `order.completed` where `status` is `paid` starts on paid ordersonly. An Event that fails the filter is no entry: it enrolls no one and is not a skipped entry.
      class EventTrigger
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

        # Under `again`, the least time in hours from the beginning of a contact's previous enrollmentto the next; an entry sooner is skipped as `cooldown`
        def cooldown_hours
          @backing_store.get("cooldownHours")
        end

        def cooldown_hours=(value)
          @backing_store.set("cooldownHours", value)
        end

        # The Enrollment key (ADR 0165): a property of the triggering Event, such as `order_id`, bywhose value a contact may have several active enrollments at once, one per value; the entrypolicy and the cooldown count per value. An Event without the property enrolls no one and isskipped as `no_enrollment_key`; a contact has at most 10 active enrollments and 10 begun in aday, past which an entry is skipped as `enrollment_ceiling`. An exit or goal Event carrying theproperty ends only the enrollment of its value. Empty, a contact has one active enrollment.
        def enrollment_key
          @backing_store.get("enrollmentKey")
        end

        def enrollment_key=(value)
          @backing_store.set("enrollmentKey", value)
        end

        # Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule's enroll action
        def entry_policy
          @backing_store.get("entryPolicy")
        end

        def entry_policy=(value)
          @backing_store.set("entryPolicy", value)
        end

        # The tests of the Event's own properties it must pass; absent, every Event of the actionenrolls. Equality tests of `tag` on contact.tagged and contact.untagged must name a Tag ofthe Workspace. Equality tests of `customFieldKey` on contact.field_changed must name aCustom field of the Workspace. On a message's sent, delivery and engagement Events it mayname the Broadcast or Automation thatsent the message (`sentBy`).
        def filter
          @backing_store.get("filter")
        end

        def filter=(value)
          @backing_store.set("filter", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The System or customer Event that starts an Automation.
        def selection
          @backing_store.get("selection")
        end

        def selection=(value)
          @backing_store.set("selection", value)
        end

        # Instantiates a new EventTrigger and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a event_trigger
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EventTrigger.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "cooldownHours" => ->(n) { @backing_store.set("cooldownHours", n.get_number_value) },
            "enrollmentKey" => ->(n) { @backing_store.set("enrollmentKey", n.get_string_value) },
            "entryPolicy" => ->(n) { @backing_store.set("entryPolicy", n.get_enum_value(Sphericon::Generated::Models::EntryPolicy)) },
            "filter" => ->(n) { @backing_store.set("filter", n.get_object_value(->(pn) { Sphericon::Generated::Models::EventFilter.create_from_discriminator_value(pn) })) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::EventTriggerKind)) },
            "selection" => ->(n) { @backing_store.set("selection", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationStartSelection.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("cooldownHours", @backing_store.get("cooldownHours"))
          writer.write_string_value("enrollmentKey", @backing_store.get("enrollmentKey"))
          writer.write_enum_value("entryPolicy", @backing_store.get("entryPolicy"))
          writer.write_object_value("filter", @backing_store.get("filter"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_object_value("selection", @backing_store.get("selection"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
