# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A figure of a Split the comparison does not give, and why
      class AbsentFigure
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

        # What a figure of a Split's comparison is: the share of counted enrollments whose contact recordedthe goal action within the Conversion window, the share of tracked messages clicked, or therevenue per tracked message
        def figure
          @backing_store.get("figure")
        end

        def figure=(value)
          @backing_store.set("figure", value)
        end

        # Why a figure of a Split is not given
        def reason
          @backing_store.get("reason")
        end

        def reason=(value)
          @backing_store.set("reason", value)
        end

        # Instantiates a new AbsentFigure and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a absent_figure
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AbsentFigure.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "figure" => ->(n) { @backing_store.set("figure", n.get_enum_value(Sphericon::Generated::Models::ComparedFigure)) },
            "reason" => ->(n) { @backing_store.set("reason", n.get_enum_value(Sphericon::Generated::Models::AbsentFigureReason)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("figure", @backing_store.get("figure"))
          writer.write_enum_value("reason", @backing_store.get("reason"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
