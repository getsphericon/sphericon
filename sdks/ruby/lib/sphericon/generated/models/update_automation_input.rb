# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft's, else the liveversion's, and only publishing makes the draft live.
      class UpdateAutomationInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Event matchers that end an active enrollment early; replaces the list, omitted keeps it
        def exit_events
          @backing_store.get("exitEvents")
        end

        def exit_events=(value)
          @backing_store.set("exitEvents", value)
        end

        # The Event matcher that ends an active enrollment as goal_reached; null removes it, omittedkeeps it
        def goal_event
          @backing_store.get("goalEvent")
        end

        def goal_event=(value)
          @backing_store.set("goalEvent", value)
        end

        # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The name recipients see on their Preference page. Changes at once. Null clears it when the live version has no Send step.
        def public_name
          @backing_store.get("publicName")
        end

        def public_name=(value)
          @backing_store.set("publicName", value)
        end

        # The version's Steps: its root path
        def steps
          @backing_store.get("steps")
        end

        def steps=(value)
          @backing_store.set("steps", value)
        end

        # The topic the automation belongs to (ADR 0276); null removes it, omitted keeps it. It belongs to the automation, not to a version: it needs no Publish and acts at once. It is fixed once a marketing message of the automation was sent: a change or a removal is then refused with 409 `topic_fixed`, and a new automation is the way. Adding one to an automation with none is always allowed, a Test send does not count as a message sent, and an archived topic cannot be given.
        def topic_id
          @backing_store.get("topicId")
        end

        def topic_id=(value)
          @backing_store.set("topicId", value)
        end

        # What enrolls a contact; replaces the Trigger, its filter, entry policy, cooldown andEnrollment key with it, and omitted keeps it
        def trigger
          @backing_store.get("trigger")
        end

        def trigger=(value)
          @backing_store.set("trigger", value)
        end

        # Instantiates a new UpdateAutomationInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a update_automation_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          UpdateAutomationInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "exitEvents" => ->(n) { @backing_store.set("exitEvents", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationExitMatcherInput.create_from_discriminator_value(pn) })) },
            "goalEvent" => ->(n) { @backing_store.set("goalEvent", n.get_object_value(->(pn) { Sphericon::Generated::Models::EventMatcherInput.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "publicName" => ->(n) { @backing_store.set("publicName", n.get_string_value) },
            "steps" => ->(n) { @backing_store.set("steps", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPathInput.create_from_discriminator_value(pn) })) },
            "topicId" => ->(n) { @backing_store.set("topicId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "trigger" => ->(n) { @backing_store.set("trigger", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationTriggerInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("exitEvents", @backing_store.get("exitEvents"))
          writer.write_object_value("goalEvent", @backing_store.get("goalEvent"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_string_value("publicName", @backing_store.get("publicName"))
          writer.write_object_value("steps", @backing_store.get("steps"))
          writer.write_object_value("topicId", @backing_store.get("topicId"))
          writer.write_object_value("trigger", @backing_store.get("trigger"))
        end
      end
    end
  end
end
