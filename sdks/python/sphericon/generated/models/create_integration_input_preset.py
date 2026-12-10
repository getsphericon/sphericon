from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .create_integration_input_preset_member1 import CreateIntegrationInput_presetMember1

@dataclass
class CreateIntegrationInput_preset(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes CreateIntegrationInput_presetMember1, str
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type CreateIntegrationInput_presetMember1
    create_integration_input_preset_member1: Optional[CreateIntegrationInput_presetMember1] = None
    # Composed type representation for type str
    string: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateIntegrationInput_preset:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateIntegrationInput_preset
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = CreateIntegrationInput_preset()
        if string_value := parse_node.get_str_value():
            result.string = string_value
        else:
            from .create_integration_input_preset_member1 import CreateIntegrationInput_presetMember1

            result.create_integration_input_preset_member1 = CreateIntegrationInput_presetMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .create_integration_input_preset_member1 import CreateIntegrationInput_presetMember1

        if self.create_integration_input_preset_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.create_integration_input_preset_member1)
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
            writer.write_object_value(None, self.create_integration_input_preset_member1)
    

