from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .dns_record import DnsRecord
    from .email_address import EmailAddress
    from .sending_domain_envelope import SendingDomainEnvelope
    from .timestamp import Timestamp

@dataclass
class SendingDomainResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    Sending domain (ADR 0010). sphericon generates the DKIM keypair; the caller publishes theDKIM TXT record. The private key is never returned. `verified` is re-checked in thebackground: the domain loses it (`verificationLostAt`) if the DNS record disappears. Its`verifiedAt` is kept after a loss: `verified` means a `verifiedAt` and no `verificationLostAt`since.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # The default `Reply-To` every email from the domain carries unless the message names its own; null = none (ADR 0257). Changing it does not touch verification.
    default_reply_to: Optional[EmailAddress] = None
    # When the domain was deleted (discarded); null while it is kept. A deleted domain is no longer listed, is read-only, is never checked again and cannot be restored, but stays readable by id.
    discarded_at: Optional[Timestamp] = None
    # The required DKIM TXT record
    dkim_record: Optional[DnsRecord] = None
    # DKIM selector; the record host is "<selector>._domainkey.<domain>"
    dkim_selector: Optional[str] = None
    # When a DMARC lookup of the domain most recently answered, the record found or not (null = none has)
    dmarc_checked_at: Optional[Timestamp] = None
    # When a lookup first found a DMARC record published for the domain, at the domain or a parentof it (the DNS tree walk of RFC 9989) (null = the last lookup found none, or none has answered).The domain is bulk-ready while it is set (ADR 0012); it never gates sending.
    dmarc_found_at: Optional[Timestamp] = None
    # The suggested DMARC TXT record (advisory bulk-readiness signal)
    dmarc_record: Optional[DnsRecord] = None
    # The authenticated domain, e.g. "mail.acme.com"
    domain: Optional[str] = None
    # The envelope of each email Integration of the Workspace, the Test inbox excepted, in the orderof their ids (ADR 0184). SPF is checked on the envelope, not on the Sending domain, so thedomain has no SPF record of its own; it never gates sending.
    envelopes: Optional[list[SendingDomainEnvelope]] = None
    # Unique identifier
    id: Optional[str] = None
    # When the DNS record was most recently checked (null = never)
    last_checked_at: Optional[Timestamp] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    # When a re-check most recently found the verified DKIM DNS gone (null = not lost: never verified, or verified again since)
    verification_lost_at: Optional[Timestamp] = None
    # Whether the domain is verified now: its DNS record was found
    verified: Optional[bool] = None
    # When the domain most recently became verified (null = it has not been, or the resource has dropped the moment)
    verified_at: Optional[Timestamp] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SendingDomainResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SendingDomainResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SendingDomainResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .dns_record import DnsRecord
        from .email_address import EmailAddress
        from .sending_domain_envelope import SendingDomainEnvelope
        from .timestamp import Timestamp

        from .dns_record import DnsRecord
        from .email_address import EmailAddress
        from .sending_domain_envelope import SendingDomainEnvelope
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "defaultReplyTo": lambda n : setattr(self, 'default_reply_to', n.get_object_value(EmailAddress)),
            "discardedAt": lambda n : setattr(self, 'discarded_at', n.get_object_value(Timestamp)),
            "dkimRecord": lambda n : setattr(self, 'dkim_record', n.get_object_value(DnsRecord)),
            "dkimSelector": lambda n : setattr(self, 'dkim_selector', n.get_str_value()),
            "dmarcCheckedAt": lambda n : setattr(self, 'dmarc_checked_at', n.get_object_value(Timestamp)),
            "dmarcFoundAt": lambda n : setattr(self, 'dmarc_found_at', n.get_object_value(Timestamp)),
            "dmarcRecord": lambda n : setattr(self, 'dmarc_record', n.get_object_value(DnsRecord)),
            "domain": lambda n : setattr(self, 'domain', n.get_str_value()),
            "envelopes": lambda n : setattr(self, 'envelopes', n.get_collection_of_object_values(SendingDomainEnvelope)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "lastCheckedAt": lambda n : setattr(self, 'last_checked_at', n.get_object_value(Timestamp)),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
            "verificationLostAt": lambda n : setattr(self, 'verification_lost_at', n.get_object_value(Timestamp)),
            "verified": lambda n : setattr(self, 'verified', n.get_bool_value()),
            "verifiedAt": lambda n : setattr(self, 'verified_at', n.get_object_value(Timestamp)),
        }
        return fields
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("defaultReplyTo", self.default_reply_to)
        writer.write_object_value("discardedAt", self.discarded_at)
        writer.write_object_value("dkimRecord", self.dkim_record)
        writer.write_str_value("dkimSelector", self.dkim_selector)
        writer.write_object_value("dmarcCheckedAt", self.dmarc_checked_at)
        writer.write_object_value("dmarcFoundAt", self.dmarc_found_at)
        writer.write_object_value("dmarcRecord", self.dmarc_record)
        writer.write_str_value("domain", self.domain)
        writer.write_collection_of_object_values("envelopes", self.envelopes)
        writer.write_str_value("id", self.id)
        writer.write_object_value("lastCheckedAt", self.last_checked_at)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_object_value("verificationLostAt", self.verification_lost_at)
        writer.write_bool_value("verified", self.verified)
        writer.write_object_value("verifiedAt", self.verified_at)
        writer.write_additional_data_value(self.additional_data)
    

