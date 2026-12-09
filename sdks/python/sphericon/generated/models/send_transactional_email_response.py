from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .transactional_send_status import TransactionalSendStatus

@dataclass
class SendTransactionalEmailResponse(AdditionalDataHolder, BackedModel, Parsable):
    """
    Result of a transactional send
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The normalized destination the result applies to
    destination: Optional[str] = None
    # The id of the durable send record (the send-history trace)
    id: Optional[str] = None
    # Whether the message was sent or skipped as suppressed
    status: Optional[TransactionalSendStatus] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SendTransactionalEmailResponse:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SendTransactionalEmailResponse
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SendTransactionalEmailResponse()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .transactional_send_status import TransactionalSendStatus

        from .transactional_send_status import TransactionalSendStatus

        fields: dict[str, Callable[[Any], None]] = {
            "destination": lambda n : setattr(self, 'destination', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "status": lambda n : setattr(self, 'status', n.get_enum_value(TransactionalSendStatus)),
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
        writer.write_str_value("destination", self.destination)
        writer.write_str_value("id", self.id)
        writer.write_enum_value("status", self.status)
        writer.write_additional_data_value(self.additional_data)
    

