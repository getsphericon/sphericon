# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # SMS over some Report days
      class AnalyticsSmsFigures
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

        # The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
        def cohort
          @backing_store.get("cohort")
        end

        def cohort=(value)
          @backing_store.set("cohort", value)
        end

        # Of the texts sent, those the provider reported delivered
        def delivered
          @backing_store.get("delivered")
        end

        def delivered=(value)
          @backing_store.set("delivered", value)
        end

        # The first Report day, `YYYY-MM-DD`
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # Texts received from people on those days
        def received
          @backing_store.get("received")
        end

        def received=(value)
          @backing_store.set("received", value)
        end

        # Messages sent
        def sent
          @backing_store.get("sent")
        end

        def sent=(value)
          @backing_store.set("sent", value)
        end

        # Times a person confirmed a subscription to the Channel, or on Telegram started the bot again. A Contact added without a confirmation and a return to email are not counted here, and are in `reachable`.
        def subscribed
          @backing_store.get("subscribed")
        end

        def subscribed=(value)
          @backing_store.set("subscribed", value)
        end

        # `sent` by what asked for it
        def surfaces
          @backing_store.get("surfaces")
        end

        def surfaces=(value)
          @backing_store.set("surfaces", value)
        end

        # The last Report day, included
        def to
          @backing_store.get("to")
        end

        def to=(value)
          @backing_store.set("to", value)
        end

        # Messages handed to the provider whose answer never came: in no other figure, never sent again
        def unconfirmed
          @backing_store.get("unconfirmed")
        end

        def unconfirmed=(value)
          @backing_store.set("unconfirmed", value)
        end

        # Of the texts sent, those the provider reported undelivered
        def undelivered
          @backing_store.get("undelivered")
        end

        def undelivered=(value)
          @backing_store.set("undelivered", value)
        end

        # Undelivered ÷ sent (0–1)
        def undelivered_rate
          @backing_store.get("undeliveredRate")
        end

        def undelivered_rate=(value)
          @backing_store.set("undeliveredRate", value)
        end

        # Times a person unsubscribed on the Channel
        def unsubscribed
          @backing_store.get("unsubscribed")
        end

        def unsubscribed=(value)
          @backing_store.set("unsubscribed", value)
        end

        # Instantiates a new AnalyticsSmsFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a analytics_sms_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AnalyticsSmsFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "cohort" => ->(n) { @backing_store.set("cohort", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsClickCohort.create_from_discriminator_value(pn) })) },
            "delivered" => ->(n) { @backing_store.set("delivered", n.get_number_value) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "received" => ->(n) { @backing_store.set("received", n.get_number_value) },
            "sent" => ->(n) { @backing_store.set("sent", n.get_number_value) },
            "subscribed" => ->(n) { @backing_store.set("subscribed", n.get_number_value) },
            "surfaces" => ->(n) { @backing_store.set("surfaces", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsSurfaces.create_from_discriminator_value(pn) })) },
            "to" => ->(n) { @backing_store.set("to", n.get_string_value) },
            "unconfirmed" => ->(n) { @backing_store.set("unconfirmed", n.get_number_value) },
            "undelivered" => ->(n) { @backing_store.set("undelivered", n.get_number_value) },
            "undeliveredRate" => ->(n) { @backing_store.set("undeliveredRate", n.get_float_value) },
            "unsubscribed" => ->(n) { @backing_store.set("unsubscribed", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("cohort", @backing_store.get("cohort"))
          writer.write_number_value("delivered", @backing_store.get("delivered"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_number_value("received", @backing_store.get("received"))
          writer.write_number_value("sent", @backing_store.get("sent"))
          writer.write_number_value("subscribed", @backing_store.get("subscribed"))
          writer.write_object_value("surfaces", @backing_store.get("surfaces"))
          writer.write_string_value("to", @backing_store.get("to"))
          writer.write_number_value("unconfirmed", @backing_store.get("unconfirmed"))
          writer.write_number_value("undelivered", @backing_store.get("undelivered"))
          writer.write_float_value("undeliveredRate", @backing_store.get("undeliveredRate"))
          writer.write_number_value("unsubscribed", @backing_store.get("unsubscribed"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
