# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for updating a Rule. The name is the Rule's own; the Trigger events, condition and Actions write the draft, and the ones left out keep the draft's, else the live version's.
      class UpdateRuleInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # The Actions to run, in order
        def actions
          @backing_store.get("actions")
        end

        def actions=(value)
          @backing_store.set("actions", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # A Rule's Condition: the tree of tests the Contact and the Event that fired the Rule match
        def condition
          @backing_store.get("condition")
        end

        def condition=(value)
          @backing_store.set("condition", value)
        end

        # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (422).
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The rule's `revision` the edit was made on (ADR 0119): the one it was read with
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # The Event actions that make the Rule fire; at least one
        def trigger_events
          @backing_store.get("triggerEvents")
        end

        def trigger_events=(value)
          @backing_store.set("triggerEvents", value)
        end

        # Instantiates a new UpdateRuleInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a update_rule_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          UpdateRuleInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "actions" => ->(n) { @backing_store.set("actions", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::RuleActionInput.create_from_discriminator_value(pn) })) },
            "condition" => ->(n) { @backing_store.set("condition", n.get_object_value(->(pn) { Sphericon::Generated::Models::RuleConditionInput.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "triggerEvents" => ->(n) { @backing_store.set("triggerEvents", n.get_collection_of_primitive_values(String)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("actions", @backing_store.get("actions"))
          writer.write_object_value("condition", @backing_store.get("condition"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_collection_of_primitive_values("triggerEvents", @backing_store.get("triggerEvents"))
        end
      end
    end
  end
end
