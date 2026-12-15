# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that sets a Custom field, as a request writes it. A key the catalogue has no field of, and a literal the field's type does not read, are refused.
      class SetFieldStepInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Custom field's key, one of the Workspace's catalogue
        def field
          @backing_store.get("field")
        end

        def field=(value)
          @backing_store.set("field", value)
        end

        # The Step's id; omitted, the Step is given one
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # What it writes: a Step copies a property of `trigger`, the Event the Enrollment began with, of `awaited`, the Event an earlier Wait for event arrived on, or of the body of an earlier HTTP step's response (`http`)
        def value
          @backing_store.get("value")
        end

        def value=(value)
          @backing_store.set("value", value)
        end

        # Instantiates a new SetFieldStepInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a set_field_step_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SetFieldStepInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "field" => ->(n) { @backing_store.set("field", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::SetFieldStepInputType)) },
            "value" => ->(n) { @backing_store.set("value", n.get_object_value(->(pn) { Sphericon::Generated::Models::SetFieldStepValueInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("field", @backing_store.get("field"))
          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_object_value("value", @backing_store.get("value"))
        end
      end
    end
  end
end
