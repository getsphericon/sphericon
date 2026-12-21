from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .store_order_event_history_next_cursor_member1 import StoreOrderEventHistory_nextCursorMember1

@dataclass
class StoreOrderEventHistory_nextCursor(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes StoreOrderEventHistory_nextCursorMember1, str
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type StoreOrderEventHistory_nextCursorMember1
    store_order_event_history_next_cursor_member1: Optional[StoreOrderEventHistory_nextCursorMember1] = None
    # Composed type representation for type str
    string: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> StoreOrderEventHistory_nextCursor:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: StoreOrderEventHistory_nextCursor
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = StoreOrderEventHistory_nextCursor()
        if string_value := parse_node.get_str_value():
            result.string = string_value
        else:
            from .store_order_event_history_next_cursor_member1 import StoreOrderEventHistory_nextCursorMember1

            result.store_order_event_history_next_cursor_member1 = StoreOrderEventHistory_nextCursorMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .store_order_event_history_next_cursor_member1 import StoreOrderEventHistory_nextCursorMember1

        if self.store_order_event_history_next_cursor_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.store_order_event_history_next_cursor_member1)
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.string:
            writer.write_str_value(None, self.string)
        else:
            writer.write_object_value(None, self.store_order_event_history_next_cursor_member1)
    

