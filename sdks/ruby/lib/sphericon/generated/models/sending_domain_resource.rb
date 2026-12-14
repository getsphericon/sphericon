# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Sending domain (ADR 0010). sphericon generates the DKIM keypair; the caller publishes theDKIM TXT record. The private key is never returned. `verified` is re-checked in thebackground: the domain loses it (`verificationLostAt`) if the DNS record disappears. Its`verifiedAt` is kept after a loss: `verified` means a `verifiedAt` and no `verificationLostAt`since.
      class SendingDomainResource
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

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # The default `Reply-To` every email from the domain carries unless the message names its own; null = none (ADR 0257). Changing it does not touch verification.
        def default_reply_to
          @backing_store.get("defaultReplyTo")
        end

        def default_reply_to=(value)
          @backing_store.set("defaultReplyTo", value)
        end

        # When the domain was deleted (discarded); null while it is kept. A deleted domain is no longer listed, is read-only, is never checked again and cannot be restored, but stays readable by id.
        def discarded_at
          @backing_store.get("discardedAt")
        end

        def discarded_at=(value)
          @backing_store.set("discardedAt", value)
        end

        # The required DKIM TXT record
        def dkim_record
          @backing_store.get("dkimRecord")
        end

        def dkim_record=(value)
          @backing_store.set("dkimRecord", value)
        end

        # DKIM selector; the record host is "<selector>._domainkey.<domain>"
        def dkim_selector
          @backing_store.get("dkimSelector")
        end

        def dkim_selector=(value)
          @backing_store.set("dkimSelector", value)
        end

        # When a DMARC lookup of the domain most recently answered, the record found or not (null = none has)
        def dmarc_checked_at
          @backing_store.get("dmarcCheckedAt")
        end

        def dmarc_checked_at=(value)
          @backing_store.set("dmarcCheckedAt", value)
        end

        # When a lookup first found a DMARC record published for the domain, at the domain or a parentof it (the DNS tree walk of RFC 9989) (null = the last lookup found none, or none has answered).The domain is bulk-ready while it is set (ADR 0012); it never gates sending.
        def dmarc_found_at
          @backing_store.get("dmarcFoundAt")
        end

        def dmarc_found_at=(value)
          @backing_store.set("dmarcFoundAt", value)
        end

        # The suggested DMARC TXT record (advisory bulk-readiness signal)
        def dmarc_record
          @backing_store.get("dmarcRecord")
        end

        def dmarc_record=(value)
          @backing_store.set("dmarcRecord", value)
        end

        # The authenticated domain, e.g. "mail.acme.com"
        def domain
          @backing_store.get("domain")
        end

        def domain=(value)
          @backing_store.set("domain", value)
        end

        # The envelope of each email Integration of the Workspace, the Test inbox excepted, in the orderof their ids (ADR 0184). SPF is checked on the envelope, not on the Sending domain, so thedomain has no SPF record of its own; it never gates sending.
        def envelopes
          @backing_store.get("envelopes")
        end

        def envelopes=(value)
          @backing_store.set("envelopes", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # When the DNS record was most recently checked (null = never)
        def last_checked_at
          @backing_store.get("lastCheckedAt")
        end

        def last_checked_at=(value)
          @backing_store.set("lastCheckedAt", value)
        end

        # Last update timestamp
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # When a re-check most recently found the verified DKIM DNS gone (null = not lost: never verified, or verified again since)
        def verification_lost_at
          @backing_store.get("verificationLostAt")
        end

        def verification_lost_at=(value)
          @backing_store.set("verificationLostAt", value)
        end

        # Whether the domain is verified now: its DNS record was found
        def verified
          @backing_store.get("verified")
        end

        def verified=(value)
          @backing_store.set("verified", value)
        end

        # When the domain most recently became verified (null = it has not been, or the resource has dropped the moment)
        def verified_at
          @backing_store.get("verifiedAt")
        end

        def verified_at=(value)
          @backing_store.set("verifiedAt", value)
        end

        # Instantiates a new SendingDomainResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sending_domain_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SendingDomainResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "defaultReplyTo" => ->(n) { @backing_store.set("defaultReplyTo", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailAddress.create_from_discriminator_value(pn) })) },
            "discardedAt" => ->(n) { @backing_store.set("discardedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "dkimRecord" => ->(n) { @backing_store.set("dkimRecord", n.get_object_value(->(pn) { Sphericon::Generated::Models::DnsRecord.create_from_discriminator_value(pn) })) },
            "dkimSelector" => ->(n) { @backing_store.set("dkimSelector", n.get_string_value) },
            "dmarcCheckedAt" => ->(n) { @backing_store.set("dmarcCheckedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "dmarcFoundAt" => ->(n) { @backing_store.set("dmarcFoundAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "dmarcRecord" => ->(n) { @backing_store.set("dmarcRecord", n.get_object_value(->(pn) { Sphericon::Generated::Models::DnsRecord.create_from_discriminator_value(pn) })) },
            "domain" => ->(n) { @backing_store.set("domain", n.get_string_value) },
            "envelopes" => ->(n) { @backing_store.set("envelopes", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::SendingDomainEnvelope.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "lastCheckedAt" => ->(n) { @backing_store.set("lastCheckedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_date_time_value) },
            "verificationLostAt" => ->(n) { @backing_store.set("verificationLostAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "verified" => ->(n) { @backing_store.set("verified", n.get_boolean_value) },
            "verifiedAt" => ->(n) { @backing_store.set("verifiedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_object_value("defaultReplyTo", @backing_store.get("defaultReplyTo"))
          writer.write_object_value("discardedAt", @backing_store.get("discardedAt"))
          writer.write_object_value("dkimRecord", @backing_store.get("dkimRecord"))
          writer.write_string_value("dkimSelector", @backing_store.get("dkimSelector"))
          writer.write_object_value("dmarcCheckedAt", @backing_store.get("dmarcCheckedAt"))
          writer.write_object_value("dmarcFoundAt", @backing_store.get("dmarcFoundAt"))
          writer.write_object_value("dmarcRecord", @backing_store.get("dmarcRecord"))
          writer.write_string_value("domain", @backing_store.get("domain"))
          writer.write_collection_of_object_values("envelopes", @backing_store.get("envelopes"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_object_value("lastCheckedAt", @backing_store.get("lastCheckedAt"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_object_value("verificationLostAt", @backing_store.get("verificationLostAt"))
          writer.write_boolean_value("verified", @backing_store.get("verified"))
          writer.write_object_value("verifiedAt", @backing_store.get("verifiedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
