from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .attention_bounces import AttentionBounces
    from .attention_webhook_data_object import AttentionWebhookData_object
    from .timestamp import Timestamp

@dataclass
class AttentionWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data sent to a receiver of needs_attention.opened or needs_attention.resolved.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, as they stood when the item opened; null on any other item and on needs_attention.resolved.
    bounces: Optional[AttentionBounces] = None
    # The kind, an open enum (ADR 0345): `AttentionWebhookKind` lists the kinds known today, and a later release may add one, so a receiver accepts a string it does not know and ignores it. It is a plain string, as the generators ogen and Kiota cannot take `anyOf` of a string and its enum.
    kind: Optional[str] = None
    # The object property
    object: Optional[AttentionWebhookData_object] = None
    # When the observer first found the item clear; null on needs_attention.opened.
    resolved_at: Optional[Timestamp] = None
    # When the source became blocked, or when first observed blocked if the source has no start time.
    started_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AttentionWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AttentionWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AttentionWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .attention_bounces import AttentionBounces
        from .attention_webhook_data_object import AttentionWebhookData_object
        from .timestamp import Timestamp

        from .attention_bounces import AttentionBounces
        from .attention_webhook_data_object import AttentionWebhookData_object
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "bounces": lambda n : setattr(self, 'bounces', n.get_object_value(AttentionBounces)),
            "kind": lambda n : setattr(self, 'kind', n.get_str_value()),
            "object": lambda n : setattr(self, 'object', n.get_object_value(AttentionWebhookData_object)),
            "resolvedAt": lambda n : setattr(self, 'resolved_at', n.get_object_value(Timestamp)),
            "startedAt": lambda n : setattr(self, 'started_at', n.get_datetime_value()),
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
        writer.write_object_value("bounces", self.bounces)
        writer.write_str_value("kind", self.kind)
        writer.write_object_value("object", self.object)
        writer.write_object_value("resolvedAt", self.resolved_at)
        writer.write_datetime_value("startedAt", self.started_at)
        writer.write_additional_data_value(self.additional_data)
    

