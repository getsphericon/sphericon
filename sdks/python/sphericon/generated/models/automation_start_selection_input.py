from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_start_system_selection_input import AutomationStartSystemSelectionInput
    from .customer_event_selection_input import CustomerEventSelectionInput
    from .instance_activity_event_selection_input import InstanceActivityEventSelectionInput

@dataclass
class AutomationStartSelectionInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes AutomationStartSystemSelectionInput, CustomerEventSelectionInput, InstanceActivityEventSelectionInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type AutomationStartSystemSelectionInput
    automation_start_system_selection_input: Optional[AutomationStartSystemSelectionInput] = None
    # Composed type representation for type CustomerEventSelectionInput
    customer_event_selection_input: Optional[CustomerEventSelectionInput] = None
    # Composed type representation for type InstanceActivityEventSelectionInput
    instance_activity_event_selection_input: Optional[InstanceActivityEventSelectionInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationStartSelectionInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationStartSelectionInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = AutomationStartSelectionInput()
        if mapping_value and mapping_value.casefold() == "system".casefold():
            from .automation_start_system_selection_input import AutomationStartSystemSelectionInput

            result.automation_start_system_selection_input = AutomationStartSystemSelectionInput()
        elif mapping_value and mapping_value.casefold() == "customer".casefold():
            from .customer_event_selection_input import CustomerEventSelectionInput

            result.customer_event_selection_input = CustomerEventSelectionInput()
        elif mapping_value and mapping_value.casefold() == "instanceActivity".casefold():
            from .instance_activity_event_selection_input import InstanceActivityEventSelectionInput

            result.instance_activity_event_selection_input = InstanceActivityEventSelectionInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_start_system_selection_input import AutomationStartSystemSelectionInput
        from .customer_event_selection_input import CustomerEventSelectionInput
        from .instance_activity_event_selection_input import InstanceActivityEventSelectionInput

        if self.automation_start_system_selection_input:
            return self.automation_start_system_selection_input.get_field_deserializers()
        if self.customer_event_selection_input:
            return self.customer_event_selection_input.get_field_deserializers()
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
        if self.automation_start_system_selection_input is not None:
            writer.write_object_value(None, self.automation_start_system_selection_input)
        elif self.customer_event_selection_input is not None:
            writer.write_object_value(None, self.customer_event_selection_input)
        elif self.instance_activity_event_selection_input is not None:
            writer.write_object_value(None, self.instance_activity_event_selection_input)
    

