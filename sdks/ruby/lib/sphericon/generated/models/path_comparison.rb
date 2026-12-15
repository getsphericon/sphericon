# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A path of a Split against the first on one figure
      class PathComparison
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

        # The first path of the Split
        def control
          @backing_store.get("control")
        end

        def control=(value)
          @backing_store.set("control", value)
        end

        # The path's value minus the control's, given while collecting too
        def difference
          @backing_store.get("difference")
        end

        def difference=(value)
          @backing_store.set("difference", value)
        end

        # Whether the path is better or worse than the control; present only when `status` is `significant`
        def direction
          @backing_store.get("direction")
        end

        def direction=(value)
          @backing_store.set("direction", value)
        end

        # What a figure of a Split's comparison is: the share of counted enrollments whose contact recordedthe goal action within the Conversion window, the share of tracked messages clicked, or therevenue per tracked message
        def figure
          @backing_store.get("figure")
        end

        def figure=(value)
          @backing_store.set("figure", value)
        end

        # The lower bound of the true difference at 95% shared over the Split's comparisons; absent while the interval has no width to give (a side with under two samples, or no variance at all)
        def lower
          @backing_store.get("lower")
        end

        def lower=(value)
          @backing_store.set("lower", value)
        end

        # The path compared with it
        def path
          @backing_store.get("path")
        end

        def path=(value)
          @backing_store.set("path", value)
        end

        # What a comparison says: `collecting` until each side holds 100 counted samples and 10successes, then `significant` when its interval at 95% (shared over every comparison of the Split)excludes zero, else `not_significant`. The reading stays valid however often it is read.
        def status
          @backing_store.get("status")
        end

        def status=(value)
          @backing_store.set("status", value)
        end

        # The upper bound of the true difference, absent as `lower` is
        def upper
          @backing_store.get("upper")
        end

        def upper=(value)
          @backing_store.set("upper", value)
        end

        # Instantiates a new PathComparison and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a path_comparison
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          PathComparison.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "control" => ->(n) { @backing_store.set("control", n.get_object_value(->(pn) { Sphericon::Generated::Models::ComparedPath.create_from_discriminator_value(pn) })) },
            "difference" => ->(n) { @backing_store.set("difference", n.get_float_value) },
            "direction" => ->(n) { @backing_store.set("direction", n.get_enum_value(Sphericon::Generated::Models::ComparisonDirection)) },
            "figure" => ->(n) { @backing_store.set("figure", n.get_enum_value(Sphericon::Generated::Models::ComparedFigure)) },
            "lower" => ->(n) { @backing_store.set("lower", n.get_float_value) },
            "path" => ->(n) { @backing_store.set("path", n.get_object_value(->(pn) { Sphericon::Generated::Models::ComparedPath.create_from_discriminator_value(pn) })) },
            "status" => ->(n) { @backing_store.set("status", n.get_enum_value(Sphericon::Generated::Models::ComparisonStatus)) },
            "upper" => ->(n) { @backing_store.set("upper", n.get_float_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("control", @backing_store.get("control"))
          writer.write_float_value("difference", @backing_store.get("difference"))
          writer.write_enum_value("direction", @backing_store.get("direction"))
          writer.write_enum_value("figure", @backing_store.get("figure"))
          writer.write_float_value("lower", @backing_store.get("lower"))
          writer.write_object_value("path", @backing_store.get("path"))
          writer.write_enum_value("status", @backing_store.get("status"))
          writer.write_float_value("upper", @backing_store.get("upper"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
