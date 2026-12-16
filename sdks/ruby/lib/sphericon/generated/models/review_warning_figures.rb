# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The figures behind a warning; each is present for the warnings it is about
      class ReviewWarningFigures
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

        # The most messages the sending domain sent in one day over the last 90 days, in the workspace's time zone, test sends left out; zero without history (`volume_jump`)
        def busiest_day
          @backing_store.get("busiestDay")
        end

        def busiest_day=(value)
          @backing_store.set("busiestDay", value)
        end

        # When the send cap would have let the broadcast out in full (`send_cap`)
        def finishes_at
          @backing_store.get("finishesAt")
        end

        def finishes_at=(value)
          @backing_store.set("finishesAt", value)
        end

        # The messages per 24 hours the send cap lets out (`send_cap`)
        def per_day
          @backing_store.get("perDay")
        end

        def per_day=(value)
          @backing_store.set("perDay", value)
        end

        # The recipients the broadcast would take now (`send_cap`, `volume_jump`)
        def recipients
          @backing_store.get("recipients")
        end

        def recipients=(value)
          @backing_store.set("recipients", value)
        end

        # The sending domain the broadcast goes out from (`volume_jump`)
        def sending_domain
          @backing_store.get("sendingDomain")
        end

        def sending_domain=(value)
          @backing_store.set("sendingDomain", value)
        end

        # Instantiates a new ReviewWarningFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a review_warning_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ReviewWarningFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "busiestDay" => ->(n) { @backing_store.set("busiestDay", n.get_number_value) },
            "finishesAt" => ->(n) { @backing_store.set("finishesAt", n.get_date_time_value) },
            "perDay" => ->(n) { @backing_store.set("perDay", n.get_number_value) },
            "recipients" => ->(n) { @backing_store.set("recipients", n.get_number_value) },
            "sendingDomain" => ->(n) { @backing_store.set("sendingDomain", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("busiestDay", @backing_store.get("busiestDay"))
          writer.write_date_time_value("finishesAt", @backing_store.get("finishesAt"))
          writer.write_number_value("perDay", @backing_store.get("perDay"))
          writer.write_number_value("recipients", @backing_store.get("recipients"))
          writer.write_string_value("sendingDomain", @backing_store.get("sendingDomain"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
