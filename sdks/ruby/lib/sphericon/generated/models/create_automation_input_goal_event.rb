# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Event matcher that ends an active enrollment as goal_reached; it may share an action withthe trigger and the exits. Null or omitted is none.
      class CreateAutomationInputGoalEvent < Sphericon::Generated::Models::EventMatcherInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Instantiates a new CreateAutomationInputGoalEvent and sets the default values.
        # @return a void
        def initialize
          super
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_automation_input_goal_event
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateAutomationInputGoalEvent.new
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          super
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
