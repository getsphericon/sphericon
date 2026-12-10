# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A rate as the (numerator, denominator, rate) triple (ADR 0011). The rate is null when it isundefined: when the denominator is zero, and for the Complaint rate while its denominator isunder the volume floor (ADR 0185). An undefined rate is never reported as 0; the counts alwaysshow.
      class RateTriple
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

        # The population the rate is over
        def denominator
          @backing_store.get("denominator")
        end

        def denominator=(value)
          @backing_store.set("denominator", value)
        end

        # Events counted against the rate
        def numerator
          @backing_store.get("numerator")
        end

        def numerator=(value)
          @backing_store.set("numerator", value)
        end

        # numerator / denominator, null when the rate is undefined, never reported as 0
        def rate
          @backing_store.get("rate")
        end

        def rate=(value)
          @backing_store.set("rate", value)
        end

        # Instantiates a new RateTriple and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a rate_triple
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          RateTriple.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "denominator" => ->(n) { @backing_store.set("denominator", n.get_number_value) },
            "numerator" => ->(n) { @backing_store.set("numerator", n.get_number_value) },
            "rate" => ->(n) { @backing_store.set("rate", n.get_object_value(->(pn) { Sphericon::Generated::Models::RateTripleRate.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("denominator", @backing_store.get("denominator"))
          writer.write_number_value("numerator", @backing_store.get("numerator"))
          writer.write_object_value("rate", @backing_store.get("rate"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
