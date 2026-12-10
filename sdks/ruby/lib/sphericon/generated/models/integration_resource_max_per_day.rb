# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes IntegrationResourceMaxPerDayMember1, number
      class IntegrationResourceMaxPerDay
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type number
        def integer
          @backing_store.get("integer")
        end

        def integer=(value)
          @backing_store.set("integer", value)
        end

        # Composed type representation for type IntegrationResourceMaxPerDayMember1
        def integration_resource_max_per_day_member1
          @backing_store.get("IntegrationResource_maxPerDayMember1")
        end

        def integration_resource_max_per_day_member1=(value)
          @backing_store.set("IntegrationResource_maxPerDayMember1", value)
        end

        # Instantiates a new IntegrationResourceMaxPerDay and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a integration_resource_max_per_day
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = IntegrationResourceMaxPerDay.new
          val_integer = parse_node.get_number_value
          if !val_integer.nil?
            result.integer = val_integer
          else
            result.integration_resource_max_per_day_member1 = Sphericon::Generated::Models::IntegrationResourceMaxPerDayMember1.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("IntegrationResource_maxPerDayMember1")) if @backing_store.get("IntegrationResource_maxPerDayMember1")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          if !@backing_store.get("integer").nil?
            writer.write_number_value(nil, @backing_store.get("integer"))
          else
            composed_values = [@backing_store.get("IntegrationResource_maxPerDayMember1")].compact
            writer.write_object_value(nil, *composed_values) unless composed_values.empty?
          end
        end
      end
    end
  end
end
