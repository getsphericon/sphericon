from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .integration_provider import IntegrationProvider
    from .mail_from_record import MailFromRecord
    from .sending_domain_envelope_permission_needed import SendingDomainEnvelope_permissionNeeded
    from .sending_domain_envelope_state import SendingDomainEnvelopeState
    from .sending_domain_mail_from import SendingDomainMailFrom
    from .timestamp import Timestamp

@dataclass
class SendingDomainEnvelope(AdditionalDataHolder, BackedModel, Parsable):
    """
    The envelope one email Integration of the Workspace sends the Sending domain's mail with(ADR 0184), read with the domain's checks. The app reads it; a custom MAIL FROM is set at SES bythe person, never by the app.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When the envelope was last read; null for an SMTP relay and before the first read
    checked_at: Optional[Timestamp] = None
    # The email Integration
    integration_id: Optional[str] = None
    # The Integration's name
    integration_name: Optional[str] = None
    # The custom MAIL FROM; null unless `state` is `custom`
    mail_from: Optional[SendingDomainMailFrom] = None
    # The permission the Integration's credentials need to read the identity at SES; null unless `state` is `unknown`
    permission_needed: Optional[SendingDomainEnvelope_permissionNeeded] = None
    # Its provider
    provider: Optional[IntegrationProvider] = None
    # Records for the custom or recommended MAIL FROM subdomain, MX first; empty before a check or when the envelope is unknown or set at an SMTP provider
    records: Optional[list[MailFromRecord]] = None
    # Where the envelope is set
    state: Optional[SendingDomainEnvelopeState] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SendingDomainEnvelope:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SendingDomainEnvelope
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SendingDomainEnvelope()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .integration_provider import IntegrationProvider
        from .mail_from_record import MailFromRecord
        from .sending_domain_envelope_permission_needed import SendingDomainEnvelope_permissionNeeded
        from .sending_domain_envelope_state import SendingDomainEnvelopeState
        from .sending_domain_mail_from import SendingDomainMailFrom
        from .timestamp import Timestamp

        from .integration_provider import IntegrationProvider
        from .mail_from_record import MailFromRecord
        from .sending_domain_envelope_permission_needed import SendingDomainEnvelope_permissionNeeded
        from .sending_domain_envelope_state import SendingDomainEnvelopeState
        from .sending_domain_mail_from import SendingDomainMailFrom
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "checkedAt": lambda n : setattr(self, 'checked_at', n.get_object_value(Timestamp)),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_str_value()),
            "integrationName": lambda n : setattr(self, 'integration_name', n.get_str_value()),
            "mailFrom": lambda n : setattr(self, 'mail_from', n.get_object_value(SendingDomainMailFrom)),
            "permissionNeeded": lambda n : setattr(self, 'permission_needed', n.get_object_value(SendingDomainEnvelope_permissionNeeded)),
            "provider": lambda n : setattr(self, 'provider', n.get_enum_value(IntegrationProvider)),
            "records": lambda n : setattr(self, 'records', n.get_collection_of_object_values(MailFromRecord)),
            "state": lambda n : setattr(self, 'state', n.get_enum_value(SendingDomainEnvelopeState)),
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
        writer.write_object_value("checkedAt", self.checked_at)
        writer.write_str_value("integrationId", self.integration_id)
        writer.write_str_value("integrationName", self.integration_name)
        writer.write_object_value("mailFrom", self.mail_from)
        writer.write_object_value("permissionNeeded", self.permission_needed)
        writer.write_enum_value("provider", self.provider)
        writer.write_collection_of_object_values("records", self.records)
        writer.write_enum_value("state", self.state)
        writer.write_additional_data_value(self.additional_data)
    

