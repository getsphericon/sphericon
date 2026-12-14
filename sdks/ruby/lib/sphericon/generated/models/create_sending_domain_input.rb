# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Add a Sending domain; mints the DKIM keypair and returns the DNS records to publish.
      class CreateSendingDomainInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The default `Reply-To` of the domain's mail: one bare address, no display name (ADR 0257). Omitted or null, the domain has none.
        def default_reply_to
          @backing_store.get("defaultReplyTo")
        end

        def default_reply_to=(value)
          @backing_store.set("defaultReplyTo", value)
        end

        # DKIM selector; defaults to "sphericon" when omitted
        def dkim_selector
          @backing_store.get("dkimSelector")
        end

        def dkim_selector=(value)
          @backing_store.set("dkimSelector", value)
        end

        # The domain to authenticate, e.g. "mail.acme.com" (normalized to lowercase ASCII)
        def domain
          @backing_store.get("domain")
        end

        def domain=(value)
          @backing_store.set("domain", value)
        end

        # Instantiates a new CreateSendingDomainInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_sending_domain_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateSendingDomainInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "defaultReplyTo" => ->(n) { @backing_store.set("defaultReplyTo", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailAddress.create_from_discriminator_value(pn) })) },
            "dkimSelector" => ->(n) { @backing_store.set("dkimSelector", n.get_string_value) },
            "domain" => ->(n) { @backing_store.set("domain", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("defaultReplyTo", @backing_store.get("defaultReplyTo"))
          writer.write_string_value("dkimSelector", @backing_store.get("dkimSelector"))
          writer.write_string_value("domain", @backing_store.get("domain"))
        end
      end
    end
  end
end
