# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One of the Workspace's Sending windows (ADR 0134): the hours of each day of the week, in therecipient's local time, in which a marketing message on the Channel may go out; a day it does notlist stays closed. A window with a country is for the numbers of that country and outranks theChannel's own. It opens at least once a week.
      class SendingWindow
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

        # The Channel it holds
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The country of the numbers it is for; null for every number on the Channel
        def country
          @backing_store.get("country")
        end

        def country=(value)
          @backing_store.set("country", value)
        end

        # The hours it is open, at most one entry per day
        def hours
          @backing_store.get("hours")
        end

        def hours=(value)
          @backing_store.set("hours", value)
        end

        # Instantiates a new SendingWindow and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sending_window
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SendingWindow.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::SendingWindowChannel)) },
            "country" => ->(n) { @backing_store.set("country", n.get_object_value(->(pn) { Sphericon::Generated::Models::CountryCode.create_from_discriminator_value(pn) })) },
            "hours" => ->(n) { @backing_store.set("hours", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::SendingWindowHours.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_object_value("country", @backing_store.get("country"))
          writer.write_collection_of_object_values("hours", @backing_store.get("hours"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
