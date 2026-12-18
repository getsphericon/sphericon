# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One version of a Rule's definition (ADR 0065): its Trigger events, Condition and Actions
      class RuleVersion
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The Rule's ordered Actions
        def actions
          @backing_store.get("actions")
        end

        def actions=(value)
          @backing_store.set("actions", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The Contact must match this condition for the Rule to fire; an empty group matches every Contact
        def condition
          @backing_store.get("condition")
        end

        def condition=(value)
          @backing_store.set("condition", value)
        end

        # 1 for the first version, plus one per version after it
        def number
          @backing_store.get("number")
        end

        def number=(value)
          @backing_store.set("number", value)
        end

        # The Event actions that make the Rule fire; any one of them does
        def trigger_events
          @backing_store.get("triggerEvents")
        end

        def trigger_events=(value)
          @backing_store.set("triggerEvents", value)
        end

        # Instantiates a new RuleVersion and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a rule_version
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          RuleVersion.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "actions" => ->(n) { @backing_store.set("actions", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::RuleAction.create_from_discriminator_value(pn) })) },
            "condition" => ->(n) { @backing_store.set("condition", n.get_object_value(->(pn) { Sphericon::Generated::Models::RuleCondition.create_from_discriminator_value(pn) })) },
            "number" => ->(n) { @backing_store.set("number", n.get_number_value) },
            "triggerEvents" => ->(n) { @backing_store.set("triggerEvents", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::RuleTriggerEvent.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("actions", @backing_store.get("actions"))
          writer.write_object_value("condition", @backing_store.get("condition"))
          writer.write_number_value("number", @backing_store.get("number"))
          writer.write_collection_of_object_values("triggerEvents", @backing_store.get("triggerEvents"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
