# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Branch, as a request writes it. Publish refuses it without `unknown` when a Condition countsan open or a click or tests the Enrollment's own message, and with `unknown` when none does.
      class BranchStepInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Step's id; omitted, the Step is given one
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

        # The paths, in the order their Conditions are tested: one to nine, so that with `otherwise` aBranch has at most ten (`unknown` is not counted)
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

        # The path taken when the first Condition that does not fail is unknown
        def unknown
          @backing_store.get("unknown")
        end

        def unknown=(value)
          @backing_store.set("unknown", value)
        end

        # Instantiates a new BranchStepInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a branch_step_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BranchStepInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "otherwise" => ->(n) { @backing_store.set("otherwise", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPathInput.create_from_discriminator_value(pn) })) },
            "paths" => ->(n) { @backing_store.set("paths", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::BranchPathInput.create_from_discriminator_value(pn) })) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::BranchStepInputType)) },
            "unknown" => ->(n) { @backing_store.set("unknown", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPathInput.create_from_discriminator_value(pn) })) }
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
        end
      end
    end
  end
end
