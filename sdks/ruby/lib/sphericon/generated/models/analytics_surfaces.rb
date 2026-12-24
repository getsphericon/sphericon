# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # What a Channel sent, by what asked for it
      class AnalyticsSurfaces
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

        # The automation property
        def automation
          @backing_store.get("automation")
        end

        def automation=(value)
          @backing_store.set("automation", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The broadcast property
        def broadcast
          @backing_store.get("broadcast")
        end

        def broadcast=(value)
          @backing_store.set("broadcast", value)
        end

        # The transactional property
        def transactional
          @backing_store.get("transactional")
        end

        def transactional=(value)
          @backing_store.set("transactional", value)
        end

        # Instantiates a new AnalyticsSurfaces and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a analytics_surfaces
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AnalyticsSurfaces.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automation" => ->(n) { @backing_store.set("automation", n.get_number_value) },
            "broadcast" => ->(n) { @backing_store.set("broadcast", n.get_number_value) },
            "transactional" => ->(n) { @backing_store.set("transactional", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("automation", @backing_store.get("automation"))
          writer.write_number_value("broadcast", @backing_store.get("broadcast"))
          writer.write_number_value("transactional", @backing_store.get("transactional"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
