# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes float, RateTripleRateMember1
      class RateTripleRate
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type float
        def double
          @backing_store.get("double")
        end

        def double=(value)
          @backing_store.set("double", value)
        end

        # Composed type representation for type RateTripleRateMember1
        def rate_triple_rate_member1
          @backing_store.get("RateTriple_rateMember1")
        end

        def rate_triple_rate_member1=(value)
          @backing_store.set("RateTriple_rateMember1", value)
        end

        # Instantiates a new RateTripleRate and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a rate_triple_rate
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = RateTripleRate.new
          val_double = parse_node.get_float_value
          if !val_double.nil?
            result.double = val_double
          else
            result.rate_triple_rate_member1 = Sphericon::Generated::Models::RateTripleRateMember1.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("RateTriple_rateMember1")) if @backing_store.get("RateTriple_rateMember1")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          if !@backing_store.get("double").nil?
            writer.write_float_value(nil, @backing_store.get("double"))
          else
            composed_values = [@backing_store.get("RateTriple_rateMember1")].compact
            writer.write_object_value(nil, *composed_values) unless composed_values.empty?
          end
        end
      end
    end
  end
end
