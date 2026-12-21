from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .business_operation import BusinessOperation
    from .store_order_event_outcome import StoreOrderEventOutcome

@dataclass
class StoreOrderEvent(AdditionalDataHolder, BackedModel, Parsable):
    """
    Safe processing details for a verified Business event delivery.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When a Member acknowledged this Conflict; only a conflicting delivery has it.
    acknowledged_at: Optional[datetime.datetime] = None
    # The User id of the Member who acknowledged this Conflict; absent once that User is erased.
    acknowledged_by: Optional[str] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    id: Optional[str] = None
    # The kind property
    kind: Optional[str] = None
    # The operations property
    operations: Optional[list[BusinessOperation]] = None
    # Outcome of one verified store order delivery.
    outcome: Optional[StoreOrderEventOutcome] = None
    # The receivedAt property
    received_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> StoreOrderEvent:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: StoreOrderEvent
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return StoreOrderEvent()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .business_operation import BusinessOperation
        from .store_order_event_outcome import StoreOrderEventOutcome

        from .business_operation import BusinessOperation
        from .store_order_event_outcome import StoreOrderEventOutcome

        fields: dict[str, Callable[[Any], None]] = {
            "acknowledgedAt": lambda n : setattr(self, 'acknowledged_at', n.get_datetime_value()),
            "acknowledgedBy": lambda n : setattr(self, 'acknowledged_by', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_str_value()),
            "operations": lambda n : setattr(self, 'operations', n.get_collection_of_object_values(BusinessOperation)),
            "outcome": lambda n : setattr(self, 'outcome', n.get_enum_value(StoreOrderEventOutcome)),
            "receivedAt": lambda n : setattr(self, 'received_at', n.get_datetime_value()),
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
        writer.write_datetime_value("acknowledgedAt", self.acknowledged_at)
        writer.write_str_value("acknowledgedBy", self.acknowledged_by)
        writer.write_str_value("id", self.id)
        writer.write_str_value("kind", self.kind)
        writer.write_collection_of_object_values("operations", self.operations)
        writer.write_enum_value("outcome", self.outcome)
        writer.write_datetime_value("receivedAt", self.received_at)
        writer.write_additional_data_value(self.additional_data)
    

