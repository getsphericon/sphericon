# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One of the Workspace's Frequency caps (ADR 0137): at most `maxMessages` marketing messages to oneDestination on the Channel per rolling `periodMinutes`. A cap with a country is for the numbers ofthat country and outranks the Channel's own; one with no maximum removes the cap there. EveryBroadcast and Automation message counts; Transactional messages and Test sends do not.
      class FrequencyCap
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

        # The Channel it counts on
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The country of the numbers it is for, on a phone Channel only; null for every Destination onthe Channel
        def country
          @backing_store.get("country")
        end

        def country=(value)
          @backing_store.set("country", value)
        end

        # The most marketing messages one Destination receives in the period; null removes the cap
        def max_messages
          @backing_store.get("maxMessages")
        end

        def max_messages=(value)
          @backing_store.set("maxMessages", value)
        end

        # The rolling period in minutes; null exactly when the maximum is
        def period_minutes
          @backing_store.get("periodMinutes")
        end

        def period_minutes=(value)
          @backing_store.set("periodMinutes", value)
        end

        # Instantiates a new FrequencyCap and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a frequency_cap
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          FrequencyCap.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::FrequencyCapChannel)) },
            "country" => ->(n) { @backing_store.set("country", n.get_object_value(->(pn) { Sphericon::Generated::Models::CountryCode.create_from_discriminator_value(pn) })) },
            "maxMessages" => ->(n) { @backing_store.set("maxMessages", n.get_object_value(->(pn) { Sphericon::Generated::Models::FrequencyCapMaxMessages.create_from_discriminator_value(pn) })) },
            "periodMinutes" => ->(n) { @backing_store.set("periodMinutes", n.get_object_value(->(pn) { Sphericon::Generated::Models::FrequencyCapPeriodMinutes.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_object_value("country", @backing_store.get("country"))
          writer.write_object_value("maxMessages", @backing_store.get("maxMessages"))
          writer.write_object_value("periodMinutes", @backing_store.get("periodMinutes"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
