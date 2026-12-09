from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .awaited_event_input import AwaitedEventInput
    from .awaited_message_input import AwaitedMessageInput

@dataclass
class WaitForEventAwaitsInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes AwaitedEventInput, AwaitedMessageInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type AwaitedEventInput
    awaited_event_input: Optional[AwaitedEventInput] = None
    # Composed type representation for type AwaitedMessageInput
    awaited_message_input: Optional[AwaitedMessageInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitForEventAwaitsInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitForEventAwaitsInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = WaitForEventAwaitsInput()
        if mapping_value and mapping_value.casefold() == "event".casefold():
            from .awaited_event_input import AwaitedEventInput

            result.awaited_event_input = AwaitedEventInput()
        elif mapping_value and mapping_value.casefold() == "message".casefold():
            from .awaited_message_input import AwaitedMessageInput

            result.awaited_message_input = AwaitedMessageInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .awaited_event_input import AwaitedEventInput
        from .awaited_message_input import AwaitedMessageInput

        if self.awaited_event_input:
            return self.awaited_event_input.get_field_deserializers()
        if self.awaited_message_input:
            return self.awaited_message_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.awaited_event_input is not None:
            writer.write_object_value(None, self.awaited_event_input)
        elif self.awaited_message_input is not None:
            writer.write_object_value(None, self.awaited_message_input)
    

