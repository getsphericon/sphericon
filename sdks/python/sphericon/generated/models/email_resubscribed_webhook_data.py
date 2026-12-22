from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .consent_return_via import ConsentReturnVia
    from .entity_id import EntityId
    from .sending_source_kind import SendingSourceKind

@dataclass
class EmailResubscribedWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `email.resubscribed` (ADR 0013)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Automation of an `automation` source; null on every other kind
    automation_id: Optional[EntityId] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    contact_id: Optional[str] = None
    # The email property
    email: Optional[str] = None
    # The observedAt property
    observed_at: Optional[datetime.datetime] = None
    # The Sending source the address returned to
    source: Optional[SendingSourceKind] = None
    # The Topic of a `topic` source; null on every other kind
    topic_id: Optional[EntityId] = None
    # How it returned: `confirmation`, `page` for the Preference page, or `api` where the customer's server lifted an opt-out it recorded (ADR 0270)
    via: Optional[ConsentReturnVia] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EmailResubscribedWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EmailResubscribedWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EmailResubscribedWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .consent_return_via import ConsentReturnVia
        from .entity_id import EntityId
        from .sending_source_kind import SendingSourceKind

        from .consent_return_via import ConsentReturnVia
        from .entity_id import EntityId
        from .sending_source_kind import SendingSourceKind

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_object_value(EntityId)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "email": lambda n : setattr(self, 'email', n.get_str_value()),
            "observedAt": lambda n : setattr(self, 'observed_at', n.get_datetime_value()),
            "source": lambda n : setattr(self, 'source', n.get_enum_value(SendingSourceKind)),
            "topicId": lambda n : setattr(self, 'topic_id', n.get_object_value(EntityId)),
            "via": lambda n : setattr(self, 'via', n.get_enum_value(ConsentReturnVia)),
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
        writer.write_object_value("automationId", self.automation_id)
        writer.write_str_value("contactId", self.contact_id)
        writer.write_str_value("email", self.email)
        writer.write_datetime_value("observedAt", self.observed_at)
        writer.write_enum_value("source", self.source)
        writer.write_object_value("topicId", self.topic_id)
        writer.write_enum_value("via", self.via)
        writer.write_additional_data_value(self.additional_data)
    

