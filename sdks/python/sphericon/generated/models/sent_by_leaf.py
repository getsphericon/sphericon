from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .message_sender import MessageSender
    from .sent_by_leaf_kind import SentByLeaf_kind

@dataclass
class SentByLeaf(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of what sent the message a message's sent, delivery or engagement System event is about(ADR 0153, ADR 0180): the Broadcast or the Automation named by its id, archived or not, which theEvent carries as its `broadcastId` or `automationId`. A filter of any other action refuses it, andso does one that names a Broadcast or Automation the Workspace does not have.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Broadcast's or the Automation's id
    id: Optional[str] = None
    # The kind property
    kind: Optional[SentByLeaf_kind] = None
    # Whether a Broadcast or an Automation sent it
    sender: Optional[MessageSender] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SentByLeaf:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SentByLeaf
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SentByLeaf()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .message_sender import MessageSender
        from .sent_by_leaf_kind import SentByLeaf_kind

        from .message_sender import MessageSender
        from .sent_by_leaf_kind import SentByLeaf_kind

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SentByLeaf_kind)),
            "sender": lambda n : setattr(self, 'sender', n.get_enum_value(MessageSender)),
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
        writer.write_str_value("id", self.id)
        writer.write_enum_value("kind", self.kind)
        writer.write_enum_value("sender", self.sender)
        writer.write_additional_data_value(self.additional_data)
    

