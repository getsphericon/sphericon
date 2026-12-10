# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The envelope one email Integration of the Workspace sends the Sending domain's mail with(ADR 0184), read with the domain's checks. The app reads it; a custom MAIL FROM is set at SES bythe person, never by the app.
      class SendingDomainEnvelope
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

        # When the envelope was last read; null for an SMTP relay and before the first read
        def checked_at
          @backing_store.get("checkedAt")
        end

        def checked_at=(value)
          @backing_store.set("checkedAt", value)
        end

        # The email Integration
        def integration_id
          @backing_store.get("integrationId")
        end

        def integration_id=(value)
          @backing_store.set("integrationId", value)
        end

        # The Integration's name
        def integration_name
          @backing_store.get("integrationName")
        end

        def integration_name=(value)
          @backing_store.set("integrationName", value)
        end

        # The custom MAIL FROM; null unless `state` is `custom`
        def mail_from
          @backing_store.get("mailFrom")
        end

        def mail_from=(value)
          @backing_store.set("mailFrom", value)
        end

        # The permission the Integration's credentials need to read the identity at SES; null unless `state` is `unknown`
        def permission_needed
          @backing_store.get("permissionNeeded")
        end

        def permission_needed=(value)
          @backing_store.set("permissionNeeded", value)
        end

        # Its provider
        def provider
          @backing_store.get("provider")
        end

        def provider=(value)
          @backing_store.set("provider", value)
        end

        # Records for the custom or recommended MAIL FROM subdomain, MX first; empty before a check or when the envelope is unknown or set at an SMTP provider
        def records
          @backing_store.get("records")
        end

        def records=(value)
          @backing_store.set("records", value)
        end

        # Where the envelope is set
        def state
          @backing_store.get("state")
        end

        def state=(value)
          @backing_store.set("state", value)
        end

        # Instantiates a new SendingDomainEnvelope and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sending_domain_envelope
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SendingDomainEnvelope.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "checkedAt" => ->(n) { @backing_store.set("checkedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "integrationId" => ->(n) { @backing_store.set("integrationId", n.get_string_value) },
            "integrationName" => ->(n) { @backing_store.set("integrationName", n.get_string_value) },
            "mailFrom" => ->(n) { @backing_store.set("mailFrom", n.get_object_value(->(pn) { Sphericon::Generated::Models::SendingDomainMailFrom.create_from_discriminator_value(pn) })) },
            "permissionNeeded" => ->(n) { @backing_store.set("permissionNeeded", n.get_object_value(->(pn) { Sphericon::Generated::Models::SendingDomainEnvelopePermissionNeeded.create_from_discriminator_value(pn) })) },
            "provider" => ->(n) { @backing_store.set("provider", n.get_enum_value(Sphericon::Generated::Models::IntegrationProvider)) },
            "records" => ->(n) { @backing_store.set("records", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::MailFromRecord.create_from_discriminator_value(pn) })) },
            "state" => ->(n) { @backing_store.set("state", n.get_enum_value(Sphericon::Generated::Models::SendingDomainEnvelopeState)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("checkedAt", @backing_store.get("checkedAt"))
          writer.write_string_value("integrationId", @backing_store.get("integrationId"))
          writer.write_string_value("integrationName", @backing_store.get("integrationName"))
          writer.write_object_value("mailFrom", @backing_store.get("mailFrom"))
          writer.write_object_value("permissionNeeded", @backing_store.get("permissionNeeded"))
          writer.write_enum_value("provider", @backing_store.get("provider"))
          writer.write_collection_of_object_values("records", @backing_store.get("records"))
          writer.write_enum_value("state", @backing_store.get("state"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
