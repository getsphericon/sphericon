from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_input import EventInput

@dataclass
class RecordEventsBatchInput(BackedModel, Parsable):
    """
    Request body for recording events one by one with per-item results
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Load history: the events are only recorded, so segments see them but no Automationenrolls on them and no webhook endpoint receives them. Use it to bring the events ofan earlier system into a new setup. Defaults to false.
    backfill: Optional[bool] = None
    # Events to record, at most 1000
    events: Optional[list[EventInput]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RecordEventsBatchInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RecordEventsBatchInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RecordEventsBatchInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_input import EventInput

        from .event_input import EventInput

        fields: dict[str, Callable[[Any], None]] = {
            "backfill": lambda n : setattr(self, 'backfill', n.get_bool_value()),
            "events": lambda n : setattr(self, 'events', n.get_collection_of_object_values(EventInput)),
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
        writer.write_bool_value("backfill", self.backfill)
        writer.write_collection_of_object_values("events", self.events)
    

