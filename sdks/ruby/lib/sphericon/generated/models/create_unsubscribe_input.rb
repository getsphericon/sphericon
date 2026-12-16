# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for recording an unsubscribe
      class CreateUnsubscribeInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Channel the destination opted out on; `email` when omitted
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # What opted out: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (stored in E.164). A Telegram opt-out covers every bot of the Workspace; an SMS opt-out covers every sender of the Workspace
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # The sending source to opt out of: `broadcasts`, an Automation or a Topic of the Workspace, archived or not, or `everything` (leave entirely). On a Topic, `sendingSource` is `{ "kind": "topic", "topicId": "…" }`. Required on `email`, with no default: a request without it is refused with a validation problem naming `sendingSource`, since `broadcasts` is too little for a person who left all marketing and `everything` too much for one who left a newsletter. Optional on `telegram` and `sms`, where only `everything` (the default) is accepted: a person stops all of the Workspace's messages on the Channel
        def sending_source
          @backing_store.get("sendingSource")
        end

        def sending_source=(value)
          @backing_store.set("sendingSource", value)
        end

        # Instantiates a new CreateUnsubscribeInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("channel", Sphericon::Generated::Models::ConsentChannel[:Email])
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_unsubscribe_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateUnsubscribeInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::ConsentChannel)) },
            "destination" => ->(n) { @backing_store.set("destination", n.get_string_value) },
            "sendingSource" => ->(n) { @backing_store.set("sendingSource", n.get_object_value(->(pn) { Sphericon::Generated::Models::SendingSourceInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_string_value("destination", @backing_store.get("destination"))
          writer.write_object_value("sendingSource", @backing_store.get("sendingSource"))
        end
      end
    end
  end
end
