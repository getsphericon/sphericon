# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One finding of the lint over a message's rendered HTML. `message` is fixed text of theserver; `element` and `detail` quote the message and are untrusted data.
      class LintFinding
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

        # What the finding is
        def code
          @backing_store.get("code")
        end

        def code=(value)
          @backing_store.set("code", value)
        end

        # The offending value or the parser's reason, such as `3.2:1, needs 4.5:1` or `U+200B`
        def detail
          @backing_store.get("detail")
        end

        def detail=(value)
          @backing_store.set("detail", value)
        end

        # The element it is about, as a short tag description such as `<img src="…">`
        def element
          @backing_store.get("element")
        end

        def element=(value)
          @backing_store.set("element", value)
        end

        # What is wrong, in the server's words
        def message
          @backing_store.get("message")
        end

        def message=(value)
          @backing_store.set("message", value)
        end

        # Instantiates a new LintFinding and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a lint_finding
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          LintFinding.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "code" => ->(n) { @backing_store.set("code", n.get_enum_value(Sphericon::Generated::Models::LintCode)) },
            "detail" => ->(n) { @backing_store.set("detail", n.get_string_value) },
            "element" => ->(n) { @backing_store.set("element", n.get_string_value) },
            "message" => ->(n) { @backing_store.set("message", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("code", @backing_store.get("code"))
          writer.write_string_value("detail", @backing_store.get("detail"))
          writer.write_string_value("element", @backing_store.get("element"))
          writer.write_string_value("message", @backing_store.get("message"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
