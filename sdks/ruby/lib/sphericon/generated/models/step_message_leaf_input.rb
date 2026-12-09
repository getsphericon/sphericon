# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A test of the message a send Step of the Automation sent to this Enrollment (ADR 0122): whetherit was opened or clicked, by the first human open or click stamped on it, so an open or click bya machine never counts (ADR 0053). It is unknown, never false, when the message went outuntracked, when its tracking was withdrawn since (ADR 0120), when the Step was skipped and whenthe Enrollment never passed it, so a Branch holding it needs its unknown path. The Step must be asend Step that can come before the Branch: an email Step for `opened`, any send Step for`clicked`. A Step a test names cannot be removed.
      class StepMessageLeafInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Whether the message was opened or clicked
        def engagement
          @backing_store.get("engagement")
        end

        def engagement=(value)
          @backing_store.set("engagement", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The send Step's id
        def step
          @backing_store.get("step")
        end

        def step=(value)
          @backing_store.set("step", value)
        end

        # Instantiates a new StepMessageLeafInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a step_message_leaf_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          StepMessageLeafInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "engagement" => ->(n) { @backing_store.set("engagement", n.get_enum_value(Sphericon::Generated::Models::MessageEngagement)) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::StepMessageLeafInputKind)) },
            "step" => ->(n) { @backing_store.set("step", n.get_guid_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("engagement", @backing_store.get("engagement"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_guid_value("step", @backing_store.get("step"))
        end
      end
    end
  end
end
