# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Provider limit as enforced
      class ProviderLimitStatus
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

        # Most messages per rolling 24 hours
        def per_day
          @backing_store.get("perDay")
        end

        def per_day=(value)
          @backing_store.set("perDay", value)
        end

        # Most messages per second
        def per_second
          @backing_store.get("perSecond")
        end

        def per_second=(value)
          @backing_store.set("perSecond", value)
        end

        # Messages sent through the Connection over the last 24 hours, by every Integration through it: what the provider's own quota counts
        def sent_last24h
          @backing_store.get("sentLast24h")
        end

        def sent_last24h=(value)
          @backing_store.set("sentLast24h", value)
        end

        # Reasons to review the limit; empty when there is nothing to flag
        def warnings
          @backing_store.get("warnings")
        end

        def warnings=(value)
          @backing_store.set("warnings", value)
        end

        # Instantiates a new ProviderLimitStatus and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a provider_limit_status
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ProviderLimitStatus.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "perDay" => ->(n) { @backing_store.set("perDay", n.get_object_value(->(pn) { Sphericon::Generated::Models::ProviderLimitValue.create_from_discriminator_value(pn) })) },
            "perSecond" => ->(n) { @backing_store.set("perSecond", n.get_object_value(->(pn) { Sphericon::Generated::Models::ProviderLimitValue.create_from_discriminator_value(pn) })) },
            "sentLast24h" => ->(n) { @backing_store.set("sentLast24h", n.get_number_value) },
            "warnings" => ->(n) { @backing_store.set("warnings", n.get_collection_of_enum_values(Sphericon::Generated::Models::ProviderLimitWarning)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("perDay", @backing_store.get("perDay"))
          writer.write_object_value("perSecond", @backing_store.get("perSecond"))
          writer.write_number_value("sentLast24h", @backing_store.get("sentLast24h"))
          writer.write_collection_of_enum_values("warnings", @backing_store.get("warnings"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
