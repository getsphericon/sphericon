# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Email over some Report days; every figure of its own is of the emails sent on them
      class AnalyticsEmailFigures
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

        # Emails that bounced, confirmation emails included
        def bounced
          @backing_store.get("bounced")
        end

        def bounced=(value)
          @backing_store.set("bounced", value)
        end

        # Clicked ÷ opened (0–1)
        def click_to_open_rate
          @backing_store.get("clickToOpenRate")
        end

        def click_to_open_rate=(value)
          @backing_store.set("clickToOpenRate", value)
        end

        # The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
        def cohort
          @backing_store.get("cohort")
        end

        def cohort=(value)
          @backing_store.set("cohort", value)
        end

        # Emails a person marked as spam, confirmation emails included
        def complained
          @backing_store.get("complained")
        end

        def complained=(value)
          @backing_store.set("complained", value)
        end

        # The first Report day, `YYYY-MM-DD`
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # Tracked emails a machine opened, in no rate
        def machine_opened
          @backing_store.get("machineOpened")
        end

        def machine_opened=(value)
          @backing_store.set("machineOpened", value)
        end

        # Opened ÷ tracked (0–1)
        def open_rate
          @backing_store.get("openRate")
        end

        def open_rate=(value)
          @backing_store.set("openRate", value)
        end

        # Tracked emails a person opened, each once
        def opened
          @backing_store.get("opened")
        end

        def opened=(value)
          @backing_store.set("opened", value)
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

        # Times a person unsubscribed on the Channel
        def unsubscribed
          @backing_store.get("unsubscribed")
        end

        def unsubscribed=(value)
          @backing_store.set("unsubscribed", value)
        end

        # Instantiates a new AnalyticsEmailFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a analytics_email_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AnalyticsEmailFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "bounced" => ->(n) { @backing_store.set("bounced", n.get_number_value) },
            "clickToOpenRate" => ->(n) { @backing_store.set("clickToOpenRate", n.get_object_value(->(pn) { Sphericon::Generated::Models::OpenRate.create_from_discriminator_value(pn) })) },
            "cohort" => ->(n) { @backing_store.set("cohort", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsClickCohort.create_from_discriminator_value(pn) })) },
            "complained" => ->(n) { @backing_store.set("complained", n.get_number_value) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "machineOpened" => ->(n) { @backing_store.set("machineOpened", n.get_object_value(->(pn) { Sphericon::Generated::Models::OpenCount.create_from_discriminator_value(pn) })) },
            "openRate" => ->(n) { @backing_store.set("openRate", n.get_object_value(->(pn) { Sphericon::Generated::Models::OpenRate.create_from_discriminator_value(pn) })) },
            "opened" => ->(n) { @backing_store.set("opened", n.get_object_value(->(pn) { Sphericon::Generated::Models::OpenCount.create_from_discriminator_value(pn) })) },
            "sent" => ->(n) { @backing_store.set("sent", n.get_number_value) },
            "subscribed" => ->(n) { @backing_store.set("subscribed", n.get_number_value) },
            "surfaces" => ->(n) { @backing_store.set("surfaces", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsSurfaces.create_from_discriminator_value(pn) })) },
            "to" => ->(n) { @backing_store.set("to", n.get_string_value) },
            "unconfirmed" => ->(n) { @backing_store.set("unconfirmed", n.get_number_value) },
            "unsubscribed" => ->(n) { @backing_store.set("unsubscribed", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("bounced", @backing_store.get("bounced"))
          writer.write_object_value("clickToOpenRate", @backing_store.get("clickToOpenRate"))
          writer.write_object_value("cohort", @backing_store.get("cohort"))
          writer.write_number_value("complained", @backing_store.get("complained"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_object_value("machineOpened", @backing_store.get("machineOpened"))
          writer.write_object_value("openRate", @backing_store.get("openRate"))
          writer.write_object_value("opened", @backing_store.get("opened"))
          writer.write_number_value("sent", @backing_store.get("sent"))
          writer.write_number_value("subscribed", @backing_store.get("subscribed"))
          writer.write_object_value("surfaces", @backing_store.get("surfaces"))
          writer.write_string_value("to", @backing_store.get("to"))
          writer.write_number_value("unconfirmed", @backing_store.get("unconfirmed"))
          writer.write_number_value("unsubscribed", @backing_store.get("unsubscribed"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
