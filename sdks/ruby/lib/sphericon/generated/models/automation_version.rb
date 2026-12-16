# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One version of an automation's definition: what publishing makes it do (ADR 0065)
      class AutomationVersion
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

        # The Event matchers that end an active enrollment early, as exited. Only an Event thatoccurred once the enrollment began counts; machine opens and clicks never do.
        def exit_events
          @backing_store.get("exitEvents")
        end

        def exit_events=(value)
          @backing_store.set("exitEvents", value)
        end

        # The Event matcher that ends an active enrollment as goal_reached; an Event that matches it andan exit reaches the goal. Null when there is none.
        def goal_event
          @backing_store.get("goalEvent")
        end

        def goal_event=(value)
          @backing_store.set("goalEvent", value)
        end

        # 1 for the first version, plus one per version after it
        def number
          @backing_store.get("number")
        end

        def number=(value)
          @backing_store.set("number", value)
        end

        # The version's Steps: its root path
        def steps
          @backing_store.get("steps")
        end

        def steps=(value)
          @backing_store.set("steps", value)
        end

        # Structural warnings of this exact definition. A warning alone never blocks Publish.
        def structural_warnings
          @backing_store.get("structuralWarnings")
        end

        def structural_warnings=(value)
          @backing_store.set("structuralWarnings", value)
        end

        # What enrolls a contact
        def trigger
          @backing_store.get("trigger")
        end

        def trigger=(value)
          @backing_store.set("trigger", value)
        end

        # Instantiates a new AutomationVersion and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_version
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationVersion.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "exitEvents" => ->(n) { @backing_store.set("exitEvents", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationExitMatcher.create_from_discriminator_value(pn) })) },
            "goalEvent" => ->(n) { @backing_store.set("goalEvent", n.get_object_value(->(pn) { Sphericon::Generated::Models::EventMatcher.create_from_discriminator_value(pn) })) },
            "number" => ->(n) { @backing_store.set("number", n.get_number_value) },
            "steps" => ->(n) { @backing_store.set("steps", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPath.create_from_discriminator_value(pn) })) },
            "structuralWarnings" => ->(n) { @backing_store.set("structuralWarnings", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationStructuralWarning.create_from_discriminator_value(pn) })) },
            "trigger" => ->(n) { @backing_store.set("trigger", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationTrigger.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("exitEvents", @backing_store.get("exitEvents"))
          writer.write_object_value("goalEvent", @backing_store.get("goalEvent"))
          writer.write_number_value("number", @backing_store.get("number"))
          writer.write_object_value("steps", @backing_store.get("steps"))
          writer.write_collection_of_object_values("structuralWarnings", @backing_store.get("structuralWarnings"))
          writer.write_object_value("trigger", @backing_store.get("trigger"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
