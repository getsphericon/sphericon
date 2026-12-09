# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A path of a Branch: the Condition that sends an Enrollment down it and its Steps
      class BranchPath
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

        # The Condition an Enrollment takes the path on, when no path above it is taken
        def condition
          @backing_store.get("condition")
        end

        def condition=(value)
          @backing_store.set("condition", value)
        end

        # The path's id
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The path's Steps, in order; none goes on to the Step after the Branch
        def steps
          @backing_store.get("steps")
        end

        def steps=(value)
          @backing_store.set("steps", value)
        end

        # Instantiates a new BranchPath and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a branch_path
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BranchPath.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "condition" => ->(n) { @backing_store.set("condition", n.get_object_value(->(pn) { Sphericon::Generated::Models::BranchCondition.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "steps" => ->(n) { @backing_store.set("steps", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::PathStep.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("condition", @backing_store.get("condition"))
          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_collection_of_object_values("steps", @backing_store.get("steps"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
