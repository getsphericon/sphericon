from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .count_customer_event_selection_input import CountCustomerEventSelectionInput
    from .count_system_event_selection_input import CountSystemEventSelectionInput
    from .instance_activity_event_selection_input import InstanceActivityEventSelectionInput

@dataclass
class EventCountSelectionInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes CountCustomerEventSelectionInput, CountSystemEventSelectionInput, InstanceActivityEventSelectionInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type CountCustomerEventSelectionInput
    count_customer_event_selection_input: Optional[CountCustomerEventSelectionInput] = None
    # Composed type representation for type CountSystemEventSelectionInput
    count_system_event_selection_input: Optional[CountSystemEventSelectionInput] = None
    # Composed type representation for type InstanceActivityEventSelectionInput
    instance_activity_event_selection_input: Optional[InstanceActivityEventSelectionInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventCountSelectionInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventCountSelectionInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = EventCountSelectionInput()
        if mapping_value and mapping_value.casefold() == "customer".casefold():
            from .count_customer_event_selection_input import CountCustomerEventSelectionInput

            result.count_customer_event_selection_input = CountCustomerEventSelectionInput()
        elif mapping_value and mapping_value.casefold() == "system".casefold():
            from .count_system_event_selection_input import CountSystemEventSelectionInput

            result.count_system_event_selection_input = CountSystemEventSelectionInput()
        elif mapping_value and mapping_value.casefold() == "instanceActivity".casefold():
            from .instance_activity_event_selection_input import InstanceActivityEventSelectionInput

            result.instance_activity_event_selection_input = InstanceActivityEventSelectionInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .count_customer_event_selection_input import CountCustomerEventSelectionInput
        from .count_system_event_selection_input import CountSystemEventSelectionInput
        from .instance_activity_event_selection_input import InstanceActivityEventSelectionInput

        if self.count_customer_event_selection_input:
            return self.count_customer_event_selection_input.get_field_deserializers()
        if self.count_system_event_selection_input:
            return self.count_system_event_selection_input.get_field_deserializers()
        if self.instance_activity_event_selection_input:
            return self.instance_activity_event_selection_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.count_customer_event_selection_input is not None:
            writer.write_object_value(None, self.count_customer_event_selection_input)
        elif self.count_system_event_selection_input is not None:
            writer.write_object_value(None, self.count_system_event_selection_input)
        elif self.instance_activity_event_selection_input is not None:
            writer.write_object_value(None, self.instance_activity_event_selection_input)
    

