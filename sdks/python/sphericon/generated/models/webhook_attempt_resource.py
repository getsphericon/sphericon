from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .webhook_attempt_origin import WebhookAttemptOrigin
    from .webhook_attempt_outcome import WebhookAttemptOutcome
    from .webhook_error_kind import WebhookErrorKind

@dataclass
class WebhookAttemptResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    One request the app made to a Webhook endpoint, kept for 30 days (ADR 0345).
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When the request was made
    created_at: Optional[datetime.datetime] = None
    # The delivery's `webhook-id`, shared by every attempt at the same delivery
    delivery_id: Optional[str] = None
    # The type of the event the request carried
    event_type: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # Why the request failed; absent when it was delivered
    kind: Optional[WebhookErrorKind] = None
    # How the attempt was made
    origin: Optional[WebhookAttemptOrigin] = None
    # `delivered` when the receiver answered 2xx, `failed` otherwise
    outcome: Optional[WebhookAttemptOutcome] = None
    # The HTTP status the receiver answered, when it answered
    status: Optional[int] = None
    # The Webhook endpoint the request was made to
    webhook_id: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WebhookAttemptResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WebhookAttemptResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WebhookAttemptResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .webhook_attempt_origin import WebhookAttemptOrigin
        from .webhook_attempt_outcome import WebhookAttemptOutcome
        from .webhook_error_kind import WebhookErrorKind

        from .webhook_attempt_origin import WebhookAttemptOrigin
        from .webhook_attempt_outcome import WebhookAttemptOutcome
        from .webhook_error_kind import WebhookErrorKind

        fields: dict[str, Callable[[Any], None]] = {
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "deliveryId": lambda n : setattr(self, 'delivery_id', n.get_str_value()),
            "eventType": lambda n : setattr(self, 'event_type', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(WebhookErrorKind)),
            "origin": lambda n : setattr(self, 'origin', n.get_enum_value(WebhookAttemptOrigin)),
            "outcome": lambda n : setattr(self, 'outcome', n.get_enum_value(WebhookAttemptOutcome)),
            "status": lambda n : setattr(self, 'status', n.get_int_value()),
            "webhookId": lambda n : setattr(self, 'webhook_id', n.get_str_value()),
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
        writer.write_str_value("deliveryId", self.delivery_id)
        writer.write_str_value("eventType", self.event_type)
        writer.write_str_value("id", self.id)
        writer.write_enum_value("kind", self.kind)
        writer.write_enum_value("origin", self.origin)
        writer.write_enum_value("outcome", self.outcome)
        writer.write_int_value("status", self.status)
        writer.write_str_value("webhookId", self.webhook_id)
        writer.write_additional_data_value(self.additional_data)
    

