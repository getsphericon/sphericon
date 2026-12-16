from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class AttentionBounces(AdditionalDataHolder, BackedModel, Parsable):
    """
    The hard bounces behind a Broadcast held for them (ADR 0269), as they stand when it is read
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Broadcast's messages that bounced hard
    hard_bounces: Optional[int] = None
    # The Recipients not sent to yet
    left: Optional[int] = None
    # The messages the Broadcast has sent
    sent: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AttentionBounces:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AttentionBounces
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AttentionBounces()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "hardBounces": lambda n : setattr(self, 'hard_bounces', n.get_int_value()),
            "left": lambda n : setattr(self, 'left', n.get_int_value()),
            "sent": lambda n : setattr(self, 'sent', n.get_int_value()),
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
        writer.write_int_value("hardBounces", self.hard_bounces)
        writer.write_int_value("left", self.left)
        writer.write_int_value("sent", self.sent)
        writer.write_additional_data_value(self.additional_data)
    

