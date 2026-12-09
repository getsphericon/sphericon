# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that waits before the next one, as a request writes it
      class WaitStepInput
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

        # Delay before the next Step, in seconds
        def seconds
          @backing_store.get("seconds")
        end

        def seconds=(value)
          @backing_store.set("seconds", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # Instantiates a new WaitStepInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a wait_step_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          WaitStepInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "seconds" => ->(n) { @backing_store.set("seconds", n.get_number_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::WaitStepInputType)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_number_value("seconds", @backing_store.get("seconds"))
          writer.write_enum_value("type", @backing_store.get("type"))
        end
      end
    end
  end
end
