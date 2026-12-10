# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A message a Test inbox kept instead of sending it out: what the recipient would have received
      class CapturedMessageResource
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

        # When the message was captured
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # The From address as it was, not rewritten
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # The From name; null when the message has none
        def from_name
          @backing_store.get("fromName")
        end

        def from_name=(value)
          @backing_store.set("fromName", value)
        end

        # True when the From is not on a verified Sending domain: the message would not pass the Sending-domain gate at a provider that delivers outside
        def from_unverified
          @backing_store.get("fromUnverified")
        end

        def from_unverified=(value)
          @backing_store.set("fromUnverified", value)
        end

        # The header lines the message would carry on the wire, in order
        def headers
          @backing_store.get("headers")
        end

        def headers=(value)
          @backing_store.set("headers", value)
        end

        # The HTML part
        def html
          @backing_store.get("html")
        end

        def html=(value)
          @backing_store.set("html", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The Test inbox (Integration) that captured the message
        def integration_id
          @backing_store.get("integrationId")
        end

        def integration_id=(value)
          @backing_store.set("integrationId", value)
        end

        # The URLs of the links of the HTML part, tracker links as the recipient would get them
        def links
          @backing_store.get("links")
        end

        def links=(value)
          @backing_store.set("links", value)
        end

        # The Outbound message of the send; null for a Test send, which records none
        def outbound_message_id
          @backing_store.get("outboundMessageId")
        end

        def outbound_message_id=(value)
          @backing_store.set("outboundMessageId", value)
        end

        # Normalized (lower-cased) recipient address
        def recipient
          @backing_store.get("recipient")
        end

        def recipient=(value)
          @backing_store.set("recipient", value)
        end

        # The Sending source of a Broadcast or Automation send; null for a Transactional or Test send
        def sending_source
          @backing_store.get("sendingSource")
        end

        def sending_source=(value)
          @backing_store.set("sendingSource", value)
        end

        # The subject
        def subject
          @backing_store.get("subject")
        end

        def subject=(value)
          @backing_store.set("subject", value)
        end

        # The surface that asked for the send
        def surface
          @backing_store.get("surface")
        end

        def surface=(value)
          @backing_store.set("surface", value)
        end

        # The text part
        def text
          @backing_store.get("text")
        end

        def text=(value)
          @backing_store.set("text", value)
        end

        # Instantiates a new CapturedMessageResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a captured_message_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CapturedMessageResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "fromName" => ->(n) { @backing_store.set("fromName", n.get_object_value(->(pn) { Sphericon::Generated::Models::CapturedMessageResourceFromName.create_from_discriminator_value(pn) })) },
            "fromUnverified" => ->(n) { @backing_store.set("fromUnverified", n.get_boolean_value) },
            "headers" => ->(n) { @backing_store.set("headers", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::CapturedMessageHeader.create_from_discriminator_value(pn) })) },
            "html" => ->(n) { @backing_store.set("html", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "integrationId" => ->(n) { @backing_store.set("integrationId", n.get_string_value) },
            "links" => ->(n) { @backing_store.set("links", n.get_collection_of_primitive_values(String)) },
            "outboundMessageId" => ->(n) { @backing_store.set("outboundMessageId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "recipient" => ->(n) { @backing_store.set("recipient", n.get_string_value) },
            "sendingSource" => ->(n) { @backing_store.set("sendingSource", n.get_object_value(->(pn) { Sphericon::Generated::Models::SendingSource.create_from_discriminator_value(pn) })) },
            "subject" => ->(n) { @backing_store.set("subject", n.get_string_value) },
            "surface" => ->(n) { @backing_store.set("surface", n.get_enum_value(Sphericon::Generated::Models::CapturedMessageSurface)) },
            "text" => ->(n) { @backing_store.set("text", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_object_value("fromName", @backing_store.get("fromName"))
          writer.write_boolean_value("fromUnverified", @backing_store.get("fromUnverified"))
          writer.write_collection_of_object_values("headers", @backing_store.get("headers"))
          writer.write_string_value("html", @backing_store.get("html"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("integrationId", @backing_store.get("integrationId"))
          writer.write_collection_of_primitive_values("links", @backing_store.get("links"))
          writer.write_object_value("outboundMessageId", @backing_store.get("outboundMessageId"))
          writer.write_string_value("recipient", @backing_store.get("recipient"))
          writer.write_object_value("sendingSource", @backing_store.get("sendingSource"))
          writer.write_string_value("subject", @backing_store.get("subject"))
          writer.write_enum_value("surface", @backing_store.get("surface"))
          writer.write_string_value("text", @backing_store.get("text"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
