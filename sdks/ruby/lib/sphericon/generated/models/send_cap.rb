# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Workspace's Send cap (ADR 0067): the most messages it may send per rolling 24 hours acrossall its Integrations, Transactional included. The platform sets it; the Workspace only reads it.Sends beyond it are deferred until the 24-hour window frees up, never refused; Transactional mailis never delayed. It is not a Provider limit, which each Integration sets for its own provideraccount.
      class SendCap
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

        # Messages per rolling 24 hours
        def per_day
          @backing_store.get("perDay")
        end

        def per_day=(value)
          @backing_store.set("perDay", value)
        end

        # Messages the Workspace sent over the last 24 hours
        def sent_last24h
          @backing_store.get("sentLast24h")
        end

        def sent_last24h=(value)
          @backing_store.set("sentLast24h", value)
        end

        # Instantiates a new SendCap and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a send_cap
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SendCap.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "perDay" => ->(n) { @backing_store.set("perDay", n.get_number_value) },
            "sentLast24h" => ->(n) { @backing_store.set("sentLast24h", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("perDay", @backing_store.get("perDay"))
          writer.write_number_value("sentLast24h", @backing_store.get("sentLast24h"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
