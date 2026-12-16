# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One thing a review warns of (ADR 0272). A warning never blocks a schedule or a send.
      class ReviewWarning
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

        # What the warning is
        def code
          @backing_store.get("code")
        end

        def code=(value)
          @backing_store.set("code", value)
        end

        # The figures behind the warning
        def figures
          @backing_store.get("figures")
        end

        def figures=(value)
          @backing_store.set("figures", value)
        end

        # The lint finding behind a `content` warning
        def finding
          @backing_store.get("finding")
        end

        def finding=(value)
          @backing_store.set("finding", value)
        end

        # What to know, in the server's words
        def message
          @backing_store.get("message")
        end

        def message=(value)
          @backing_store.set("message", value)
        end

        # Instantiates a new ReviewWarning and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a review_warning
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ReviewWarning.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "code" => ->(n) { @backing_store.set("code", n.get_enum_value(Sphericon::Generated::Models::ReviewWarningCode)) },
            "figures" => ->(n) { @backing_store.set("figures", n.get_object_value(->(pn) { Sphericon::Generated::Models::ReviewWarningFigures.create_from_discriminator_value(pn) })) },
            "finding" => ->(n) { @backing_store.set("finding", n.get_object_value(->(pn) { Sphericon::Generated::Models::LintFinding.create_from_discriminator_value(pn) })) },
            "message" => ->(n) { @backing_store.set("message", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("code", @backing_store.get("code"))
          writer.write_object_value("figures", @backing_store.get("figures"))
          writer.write_object_value("finding", @backing_store.get("finding"))
          writer.write_string_value("message", @backing_store.get("message"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
