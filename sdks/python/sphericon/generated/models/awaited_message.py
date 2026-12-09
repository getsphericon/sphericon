from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .awaited_message_kind import AwaitedMessage_kind
    from .message_engagement import MessageEngagement

@dataclass
class AwaitedMessage(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Wait for event waits for an open or a click of the message a send Step sent to thisEnrollment (ADR 0124), with the meaning of a Branch's test of that message (ADR 0122): its firsthuman open or click, whenever it happened, one before the Enrollment reached the Step included. Ittakes `unknown` at once when the message went out untracked or its tracking was withdrawn since(ADR 0120), when the send Step was skipped and when the Enrollment never passed it, and at thetimeout, instead of `timedOut`, when its tracking was withdrawn during the wait. The Step must be asend Step that can come before the Wait for event: an email Step for `opened`, any send Step for`clicked`. A Step it names cannot be removed.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Whether it waits for an open or a click of the message
    engagement: Optional[MessageEngagement] = None
    # The kind property
    kind: Optional[AwaitedMessage_kind] = None
    # The send Step's id
    step: Optional[UUID] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AwaitedMessage:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AwaitedMessage
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AwaitedMessage()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .awaited_message_kind import AwaitedMessage_kind
        from .message_engagement import MessageEngagement

        from .awaited_message_kind import AwaitedMessage_kind
        from .message_engagement import MessageEngagement

        fields: dict[str, Callable[[Any], None]] = {
            "engagement": lambda n : setattr(self, 'engagement', n.get_enum_value(MessageEngagement)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AwaitedMessage_kind)),
            "step": lambda n : setattr(self, 'step', n.get_uuid_value()),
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
        writer.write_enum_value("engagement", self.engagement)
        writer.write_enum_value("kind", self.kind)
        writer.write_uuid_value("step", self.step)
        writer.write_additional_data_value(self.additional_data)
    

