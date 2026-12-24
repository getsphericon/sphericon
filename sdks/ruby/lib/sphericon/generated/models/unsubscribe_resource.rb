# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A per-sending-source opt-out of marketing
      class UnsubscribeResource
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

        # The Channel the opt-out is on
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # Normalized destination: the lower-cased email address, the Telegram user id, or the phone number in E.164
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # Whether the person returned through a link of a Captured message: the opt-out then lets through only sends that a Test inbox captures, and stands for every other
        def returned_by_capture
          @backing_store.get("returnedByCapture")
        end

        def returned_by_capture=(value)
          @backing_store.set("returnedByCapture", value)
        end

        # The sending source opted out of
        def sending_source
          @backing_store.get("sendingSource")
        end

        def sending_source=(value)
          @backing_store.set("sendingSource", value)
        end

        # Instantiates a new UnsubscribeResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a unsubscribe_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          UnsubscribeResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::ConsentChannel)) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "returnedByCapture" => ->(n) { @backing_store.set("returnedByCapture", n.get_boolean_value) },
            "sendingSource" => ->(n) { @backing_store.set("sendingSource", n.get_object_value(->(pn) { Sphericon::Generated::Models::SendingSource.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_string_value("destination", @backing_store.get("destination"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_boolean_value("returnedByCapture", @backing_store.get("returnedByCapture"))
          writer.write_object_value("sendingSource", @backing_store.get("sendingSource"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
