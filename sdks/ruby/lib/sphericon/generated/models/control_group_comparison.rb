# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One figure of a Control group period, for the Control group and for the rest of the Contacts:the difference is the rest's minus the Control group's, which is what the marketing adds, withits 95% confidence interval
      class ControlGroupComparison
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

        # The figure over the Contacts of the Control group
        def control_group
          @backing_store.get("controlGroup")
        end

        def control_group=(value)
          @backing_store.set("controlGroup", value)
        end

        # `rest` minus `controlGroup`
        def difference
          @backing_store.get("difference")
        end

        def difference=(value)
          @backing_store.set("difference", value)
        end

        # The lower end of the difference's 95% confidence interval; null while either group has fewerthan two Contacts
        def lower
          @backing_store.get("lower")
        end

        def lower=(value)
          @backing_store.set("lower", value)
        end

        # The figure over every other Contact
        def rest
          @backing_store.get("rest")
        end

        def rest=(value)
          @backing_store.set("rest", value)
        end

        # The upper end of the difference's 95% confidence interval; null while either group has fewerthan two Contacts
        def upper
          @backing_store.get("upper")
        end

        def upper=(value)
          @backing_store.set("upper", value)
        end

        # Instantiates a new ControlGroupComparison and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a control_group_comparison
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ControlGroupComparison.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "controlGroup" => ->(n) { @backing_store.set("controlGroup", n.get_float_value) },
            "difference" => ->(n) { @backing_store.set("difference", n.get_float_value) },
            "lower" => ->(n) { @backing_store.set("lower", n.get_object_value(->(pn) { Sphericon::Generated::Models::ControlGroupComparisonLower.create_from_discriminator_value(pn) })) },
            "rest" => ->(n) { @backing_store.set("rest", n.get_float_value) },
            "upper" => ->(n) { @backing_store.set("upper", n.get_object_value(->(pn) { Sphericon::Generated::Models::ControlGroupComparisonUpper.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_float_value("controlGroup", @backing_store.get("controlGroup"))
          writer.write_float_value("difference", @backing_store.get("difference"))
          writer.write_object_value("lower", @backing_store.get("lower"))
          writer.write_float_value("rest", @backing_store.get("rest"))
          writer.write_object_value("upper", @backing_store.get("upper"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
