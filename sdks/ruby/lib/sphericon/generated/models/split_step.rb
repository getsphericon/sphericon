# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that sends each Enrollment down one of its paths by weight (ADR 0124): a hash of theContact, the Split and the Enrollment's ordinal chooses the path, so the same Enrollment alwaystakes the same path and a new Enrollment of the Contact draws again. In an Automation with ayearly date Trigger the anniversary year takes the ordinal's place, so the Contact draws againeach year (ADR 0126). An empty path is a holdout. The paths rejoin at the Step after the Split.
      class SplitStep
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

        # How long after an Enrollment passes the Split its goal still counts for the Split's path, indays (ADR 0192)
        def conversion_window_days
          @backing_store.get("conversionWindowDays")
        end

        def conversion_window_days=(value)
          @backing_store.set("conversionWindowDays", value)
        end

        # The Step's id
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The paths, in order. The first is the control every other path is compared with.
        def paths
          @backing_store.get("paths")
        end

        def paths=(value)
          @backing_store.set("paths", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # Instantiates a new SplitStep and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a split_step
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SplitStep.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "conversionWindowDays" => ->(n) { @backing_store.set("conversionWindowDays", n.get_number_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "paths" => ->(n) { @backing_store.set("paths", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::SplitPath.create_from_discriminator_value(pn) })) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::SplitStepType)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("conversionWindowDays", @backing_store.get("conversionWindowDays"))
          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_collection_of_object_values("paths", @backing_store.get("paths"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
