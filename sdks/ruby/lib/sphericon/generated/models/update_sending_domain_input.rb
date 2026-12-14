# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Change a Sending domain. The domain name is immutable; changing the selector moves the DKIMrecord, so the domain becomes unverified until the new record is published. The app has nosuch edit yet, so this body is /api's own.
      class UpdateSendingDomainInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # New default `Reply-To`: one bare address; `null` clears it. Changing it does not unverify the domain (ADR 0257).
        def default_reply_to
          @backing_store.get("defaultReplyTo")
        end

        def default_reply_to=(value)
          @backing_store.set("defaultReplyTo", value)
        end

        # New DKIM selector
        def dkim_selector
          @backing_store.get("dkimSelector")
        end

        def dkim_selector=(value)
          @backing_store.set("dkimSelector", value)
        end

        # Instantiates a new UpdateSendingDomainInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a update_sending_domain_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          UpdateSendingDomainInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "defaultReplyTo" => ->(n) { @backing_store.set("defaultReplyTo", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailAddress.create_from_discriminator_value(pn) })) },
            "dkimSelector" => ->(n) { @backing_store.set("dkimSelector", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("defaultReplyTo", @backing_store.get("defaultReplyTo"))
          writer.write_string_value("dkimSelector", @backing_store.get("dkimSelector"))
        end
      end
    end
  end
end
