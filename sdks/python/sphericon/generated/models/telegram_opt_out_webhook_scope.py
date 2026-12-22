from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .entity_id import EntityId
    from .sending_source_kind import SendingSourceKind

@dataclass
class TelegramOptOutWebhookScope(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Sending source the Telegram user left. Chat and provider stops cover everything.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Automation of an `automation` scope; null on every other kind
    automation_id: Optional[EntityId] = None
    # What a Sending source is: every message of the Workspace on a Channel (`everything`), all Broadcasts (`broadcasts`), one Automation (`automation`), or one Topic (`topic`, ADR 0276)
    kind: Optional[SendingSourceKind] = None
    # The Topic of a `topic` scope; null on every other kind
    topic_id: Optional[EntityId] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TelegramOptOutWebhookScope:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TelegramOptOutWebhookScope
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TelegramOptOutWebhookScope()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entity_id import EntityId
        from .sending_source_kind import SendingSourceKind

        from .entity_id import EntityId
        from .sending_source_kind import SendingSourceKind

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_object_value(EntityId)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SendingSourceKind)),
            "topicId": lambda n : setattr(self, 'topic_id', n.get_object_value(EntityId)),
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
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("topicId", self.topic_id)
        writer.write_additional_data_value(self.additional_data)
    

