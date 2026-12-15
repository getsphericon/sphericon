# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that gives one Custom field of the Contact a value, or clears it, as the Enrollment goes on to its next Step (ADR 0125). It is a Rule's Set field Action with the Step's id beside it. It never creates a Custom field and never writes a core attribute. The write is the `system` actor's and records `contact.field_changed` only when the value changes. Where the source (the `event` the Enrollment began with, the Event a Wait for event arrived on, or the body an earlier HTTP step kept) lacks the property, the Step is skipped with `no_property`; where the field's type does not read the value, with `type_mismatch`; where the field is gone from the catalogue or changed type since the version was published, with `no_field`. The Enrollment goes on in every case.
      class SetFieldStep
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

        # The Custom field's key, one of the Workspace's catalogue
        def field
          @backing_store.get("field")
        end

        def field=(value)
          @backing_store.set("field", value)
        end

        # The Step's id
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

        # What it writes
        def value
          @backing_store.get("value")
        end

        def value=(value)
          @backing_store.set("value", value)
        end

        # Instantiates a new SetFieldStep and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a set_field_step
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SetFieldStep.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "field" => ->(n) { @backing_store.set("field", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::SetFieldStepType)) },
            "value" => ->(n) { @backing_store.set("value", n.get_object_value(->(pn) { Sphericon::Generated::Models::SetFieldStepValue.create_from_discriminator_value(pn) })) }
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
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
