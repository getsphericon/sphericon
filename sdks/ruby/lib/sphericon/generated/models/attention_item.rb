# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One current item in the Workspace's Needs attention report.
      class AttentionItem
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

        # What a Needs attention item is about
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The affected object, null when the console's item has no individual object.
        def object
          @backing_store.get("object")
        end

        def object=(value)
          @backing_store.set("object", value)
        end

        # What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
        def severity
          @backing_store.get("severity")
        end

        def severity=(value)
          @backing_store.set("severity", value)
        end

        # When the problem began, when known.
        def since
          @backing_store.get("since")
        end

        def since=(value)
          @backing_store.set("since", value)
        end

        # Instantiates a new AttentionItem and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a attention_item
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AttentionItem.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::AttentionKind)) },
            "object" => ->(n) { @backing_store.set("object", n.get_object_value(->(pn) { Sphericon::Generated::Models::AttentionObject.create_from_discriminator_value(pn) })) },
            "severity" => ->(n) { @backing_store.set("severity", n.get_enum_value(Sphericon::Generated::Models::AttentionSeverity)) },
            "since" => ->(n) { @backing_store.set("since", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_object_value("object", @backing_store.get("object"))
          writer.write_enum_value("severity", @backing_store.get("severity"))
          writer.write_object_value("since", @backing_store.get("since"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
