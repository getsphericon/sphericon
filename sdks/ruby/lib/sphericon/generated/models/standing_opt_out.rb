# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An opt-out that stands on a Destination: the Sending source the person left, when, how, and the message it answered
      class StandingOptOut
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

        # The message whose link or button the person used; null for an opt-out recorded by hand or imported, made another way, or whose message is no longer named
        def message
          @backing_store.get("message")
        end

        def message=(value)
          @backing_store.set("message", value)
        end

        # When the person opted out
        def opted_out_at
          @backing_store.get("optedOutAt")
        end

        def opted_out_at=(value)
          @backing_store.set("optedOutAt", value)
        end

        # Whether the person returned through a link of a Captured message: the opt-out then lets through only sends that a Test inbox captures, and stands for every other
        def returned_by_capture
          @backing_store.get("returnedByCapture")
        end

        def returned_by_capture=(value)
          @backing_store.set("returnedByCapture", value)
        end

        # The Sending source opted out of
        def sending_source
          @backing_store.get("sendingSource")
        end

        def sending_source=(value)
          @backing_store.set("sendingSource", value)
        end

        # How the person stopped; null on an opt-out recorded before the way was kept
        def via
          @backing_store.get("via")
        end

        def via=(value)
          @backing_store.set("via", value)
        end

        # Instantiates a new StandingOptOut and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a standing_opt_out
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          StandingOptOut.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "message" => ->(n) { @backing_store.set("message", n.get_object_value(->(pn) { Sphericon::Generated::Models::OptOutMessage.create_from_discriminator_value(pn) })) },
            "optedOutAt" => ->(n) { @backing_store.set("optedOutAt", n.get_date_time_value) },
            "returnedByCapture" => ->(n) { @backing_store.set("returnedByCapture", n.get_boolean_value) },
            "sendingSource" => ->(n) { @backing_store.set("sendingSource", n.get_object_value(->(pn) { Sphericon::Generated::Models::SendingSource.create_from_discriminator_value(pn) })) },
            "via" => ->(n) { @backing_store.set("via", n.get_enum_value(Sphericon::Generated::Models::OptOutVia)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("message", @backing_store.get("message"))
          writer.write_date_time_value("optedOutAt", @backing_store.get("optedOutAt"))
          writer.write_boolean_value("returnedByCapture", @backing_store.get("returnedByCapture"))
          writer.write_object_value("sendingSource", @backing_store.get("sendingSource"))
          writer.write_enum_value("via", @backing_store.get("via"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
