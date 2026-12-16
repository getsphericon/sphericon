# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Sending domain over a limit of the deliverability warning (ADR 0273): at least 10 hardbounces that are at least 5% of what it sent, or a Complaint rate of 0.1% where it is defined,over the last 7 days. Computed live, never stored.
      class AbuseWarning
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

        # The hard bounces, or the complaints, behind the rate
        def count
          @backing_store.get("count")
        end

        def count=(value)
          @backing_store.set("count", value)
        end

        # The Sending domain over the limit
        def domain
          @backing_store.get("domain")
        end

        def domain=(value)
          @backing_store.set("domain", value)
        end

        # Which rate is over
        def metric
          @backing_store.get("metric")
        end

        def metric=(value)
          @backing_store.set("metric", value)
        end

        # The rate, 0–1
        def rate
          @backing_store.get("rate")
        end

        def rate=(value)
          @backing_store.set("rate", value)
        end

        # What the rate is over: the messages sent, or the deliveries to the Mailbox providers thatreport complaints
        def total
          @backing_store.get("total")
        end

        def total=(value)
          @backing_store.set("total", value)
        end

        # Instantiates a new AbuseWarning and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a abuse_warning
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AbuseWarning.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "count" => ->(n) { @backing_store.set("count", n.get_number_value) },
            "domain" => ->(n) { @backing_store.set("domain", n.get_string_value) },
            "metric" => ->(n) { @backing_store.set("metric", n.get_enum_value(Sphericon::Generated::Models::AbuseMetric)) },
            "rate" => ->(n) { @backing_store.set("rate", n.get_float_value) },
            "total" => ->(n) { @backing_store.set("total", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("count", @backing_store.get("count"))
          writer.write_string_value("domain", @backing_store.get("domain"))
          writer.write_enum_value("metric", @backing_store.get("metric"))
          writer.write_float_value("rate", @backing_store.get("rate"))
          writer.write_number_value("total", @backing_store.get("total"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
