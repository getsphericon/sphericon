from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .awaited_source_input import AwaitedSourceInput
    from .http_source_input import HttpSourceInput
    from .trigger_source_input import TriggerSourceInput

@dataclass
class BranchPropertySourceInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes AwaitedSourceInput, HttpSourceInput, TriggerSourceInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type AwaitedSourceInput
    awaited_source_input: Optional[AwaitedSourceInput] = None
    # Composed type representation for type HttpSourceInput
    http_source_input: Optional[HttpSourceInput] = None
    # Composed type representation for type TriggerSourceInput
    trigger_source_input: Optional[TriggerSourceInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BranchPropertySourceInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BranchPropertySourceInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = BranchPropertySourceInput()
        if mapping_value and mapping_value.casefold() == "awaited".casefold():
            from .awaited_source_input import AwaitedSourceInput

            result.awaited_source_input = AwaitedSourceInput()
        elif mapping_value and mapping_value.casefold() == "http".casefold():
            from .http_source_input import HttpSourceInput

            result.http_source_input = HttpSourceInput()
        elif mapping_value and mapping_value.casefold() == "trigger".casefold():
            from .trigger_source_input import TriggerSourceInput

            result.trigger_source_input = TriggerSourceInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .awaited_source_input import AwaitedSourceInput
        from .http_source_input import HttpSourceInput
        from .trigger_source_input import TriggerSourceInput

        if self.awaited_source_input:
            return self.awaited_source_input.get_field_deserializers()
        if self.http_source_input:
            return self.http_source_input.get_field_deserializers()
        if self.trigger_source_input:
            return self.trigger_source_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.awaited_source_input is not None:
            writer.write_object_value(None, self.awaited_source_input)
        elif self.http_source_input is not None:
            writer.write_object_value(None, self.http_source_input)
        elif self.trigger_source_input is not None:
            writer.write_object_value(None, self.trigger_source_input)
    

