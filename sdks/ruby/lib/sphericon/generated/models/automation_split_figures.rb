# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Split of one version, its paths compared with the first (ADR 0192). The figures are those ofthat version's enrollments alone
      class AutomationSplitFigures
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The figures not given, each with its reason
        def absent
          @backing_store.get("absent")
        end

        def absent=(value)
          @backing_store.set("absent", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Each path other than the first against it, on every figure given
        def comparisons
          @backing_store.get("comparisons")
        end

        def comparisons=(value)
          @backing_store.set("comparisons", value)
        end

        # How long after an enrollment passes the Split its goal still counts for its path, in days
        def conversion_window_days
          @backing_store.get("conversionWindowDays")
        end

        def conversion_window_days=(value)
          @backing_store.set("conversionWindowDays", value)
        end

        # The Split's paths in order, the control first
        def paths
          @backing_store.get("paths")
        end

        def paths=(value)
          @backing_store.set("paths", value)
        end

        # The Split's Step id, the same in every version
        def step_id
          @backing_store.get("stepId")
        end

        def step_id=(value)
          @backing_store.set("stepId", value)
        end

        # The version's number
        def version
          @backing_store.get("version")
        end

        def version=(value)
          @backing_store.set("version", value)
        end

        # Instantiates a new AutomationSplitFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_split_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationSplitFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "absent" => ->(n) { @backing_store.set("absent", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AbsentFigure.create_from_discriminator_value(pn) })) },
            "comparisons" => ->(n) { @backing_store.set("comparisons", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::PathComparison.create_from_discriminator_value(pn) })) },
            "conversionWindowDays" => ->(n) { @backing_store.set("conversionWindowDays", n.get_number_value) },
            "paths" => ->(n) { @backing_store.set("paths", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationSplitPathFigures.create_from_discriminator_value(pn) })) },
            "stepId" => ->(n) { @backing_store.set("stepId", n.get_guid_value) },
            "version" => ->(n) { @backing_store.set("version", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("absent", @backing_store.get("absent"))
          writer.write_collection_of_object_values("comparisons", @backing_store.get("comparisons"))
          writer.write_number_value("conversionWindowDays", @backing_store.get("conversionWindowDays"))
          writer.write_collection_of_object_values("paths", @backing_store.get("paths"))
          writer.write_guid_value("stepId", @backing_store.get("stepId"))
          writer.write_number_value("version", @backing_store.get("version"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
