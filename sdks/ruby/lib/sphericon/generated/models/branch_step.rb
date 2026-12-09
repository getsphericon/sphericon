# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that sends each Enrollment down the first of its paths whose Condition holds, on theContact's live data when the Enrollment reaches it (ADR 0124), and down `otherwise` when nonedoes. A Condition that is unknown for the Contact (an engagement count of a Destination that isnot tracked, ADR 0123, or a test of the Enrollment's own message that cannot be known, ADR 0122)before any holds sends it down `unknown`. The paths rejoin at the Stepafter the Branch.
      class BranchStep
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

        # The Step's id
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The path taken when no Condition holds
        def otherwise
          @backing_store.get("otherwise")
        end

        def otherwise=(value)
          @backing_store.set("otherwise", value)
        end

        # The paths, in the order their Conditions are tested
        def paths
          @backing_store.get("paths")
        end

        def paths=(value)
          @backing_store.set("paths", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # The path taken when the first Condition that does not fail is unknown; present only on aBranch whose Conditions can be unknown
        def unknown
          @backing_store.get("unknown")
        end

        def unknown=(value)
          @backing_store.set("unknown", value)
        end

        # Instantiates a new BranchStep and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a branch_step
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BranchStep.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "otherwise" => ->(n) { @backing_store.set("otherwise", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPath.create_from_discriminator_value(pn) })) },
            "paths" => ->(n) { @backing_store.set("paths", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::BranchPath.create_from_discriminator_value(pn) })) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::BranchStepType)) },
            "unknown" => ->(n) { @backing_store.set("unknown", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPath.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_object_value("otherwise", @backing_store.get("otherwise"))
          writer.write_collection_of_object_values("paths", @backing_store.get("paths"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_object_value("unknown", @backing_store.get("unknown"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
