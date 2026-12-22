# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes boolean, float, string
      class ContactFieldChangedWebhookDataNewValue
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type boolean
        def boolean
          @backing_store.get("boolean")
        end

        def boolean=(value)
          @backing_store.set("boolean", value)
        end

        # Composed type representation for type float
        def double
          @backing_store.get("double")
        end

        def double=(value)
          @backing_store.set("double", value)
        end

        # Composed type representation for type string
        def string
          @backing_store.get("string")
        end

        def string=(value)
          @backing_store.set("string", value)
        end

        # Instantiates a new ContactFieldChangedWebhookDataNewValue and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_field_changed_webhook_data_new_value
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = ContactFieldChangedWebhookDataNewValue.new
          val_boolean = parse_node.get_boolean_value
          val_double = parse_node.get_float_value
          val_string = parse_node.get_string_value
          if !val_boolean.nil?
            result.boolean = val_boolean
          elsif !val_double.nil?
            result.double = val_double
          elsif !val_string.nil?
            result.string = val_string
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          if !@backing_store.get("boolean").nil?
            writer.write_boolean_value(nil, @backing_store.get("boolean"))
          elsif !@backing_store.get("double").nil?
            writer.write_float_value(nil, @backing_store.get("double"))
          elsif !@backing_store.get("string").nil?
            writer.write_string_value(nil, @backing_store.get("string"))
          end
        end
      end
    end
  end
end
