from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_batch_status import EventBatchStatus

@dataclass
class EventBatchItemResult(AdditionalDataHolder, BackedModel, Parsable):
    """
    Per-item result of an events batch, in request order
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Why the item failed; absent when accepted
    error: Optional[str] = None
    # Zero-based position of the item in the request
    index: Optional[int] = None
    # accepted when published; failed when the item was rejected
    status: Optional[EventBatchStatus] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventBatchItemResult:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventBatchItemResult
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EventBatchItemResult()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_batch_status import EventBatchStatus

        from .event_batch_status import EventBatchStatus

        fields: dict[str, Callable[[Any], None]] = {
            "error": lambda n : setattr(self, 'error', n.get_str_value()),
            "index": lambda n : setattr(self, 'index', n.get_int_value()),
            "status": lambda n : setattr(self, 'status', n.get_enum_value(EventBatchStatus)),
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
        writer.write_str_value("error", self.error)
        writer.write_int_value("index", self.index)
        writer.write_enum_value("status", self.status)
        writer.write_additional_data_value(self.additional_data)
    

