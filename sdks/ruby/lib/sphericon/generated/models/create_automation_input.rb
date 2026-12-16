# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for creating an automation (always created inactive)
      class CreateAutomationInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Event matchers that end an active enrollment early. They may share an action with thetrigger, with each other and with the goal.
        def exit_events
          @backing_store.get("exitEvents")
        end

        def exit_events=(value)
          @backing_store.set("exitEvents", value)
        end

        # The Event matcher that ends an active enrollment as goal_reached; it may share an action withthe trigger and the exits. Null or omitted is none.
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

        # The name recipients see on their Preference page. Required at Publish if a version sends.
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

        # The topic the automation belongs to (ADR 0276): leaving the topic skips the covered email and Telegram sends in every automation in it, and SMS stays channel-wide, so the topic changes nothing there. A matching exit event ends the enrollment. Optional: null or omitted is none, and a topic can be added later. An archived topic cannot be given.
        def topic_id
          @backing_store.get("topicId")
        end

        def topic_id=(value)
          @backing_store.set("topicId", value)
        end

        # What enrolls a contact
        def trigger
          @backing_store.get("trigger")
        end

        def trigger=(value)
          @backing_store.set("trigger", value)
        end

        # Instantiates a new CreateAutomationInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_automation_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateAutomationInput.new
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
