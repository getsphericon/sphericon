# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Set field that copies one property of an Event, as a request writes it
      class SetFieldPropertyInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The property's key
        def key
          @backing_store.get("key")
        end

        def key=(value)
          @backing_store.set("key", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # Whose property it is: a Rule admits only `trigger`, the Event it fired on
        def subject
          @backing_store.get("subject")
        end

        def subject=(value)
          @backing_store.set("subject", value)
        end

        # Instantiates a new SetFieldPropertyInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a set_field_property_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SetFieldPropertyInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "key" => ->(n) { @backing_store.set("key", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::SetFieldPropertyInputKind)) },
            "subject" => ->(n) { @backing_store.set("subject", n.get_object_value(->(pn) { Sphericon::Generated::Models::RulePropertySourceInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("key", @backing_store.get("key"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_object_value("subject", @backing_store.get("subject"))
        end
      end
    end
  end
end
