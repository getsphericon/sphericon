from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .set_field_step_property_input_kind import SetFieldStepPropertyInput_kind
    from .step_property_source_input import StepPropertySourceInput

@dataclass
class SetFieldStepPropertyInput(BackedModel, Parsable):
    """
    A Set field Step's copy of one property, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The property's key
    key: Optional[str] = None
    # The kind property
    kind: Optional[SetFieldStepPropertyInput_kind] = None
    # Whose property it is: `trigger`, `awaited` with the name of a Wait for event, or `http` with the name of an HTTP step, that can come before the Step (refused on save otherwise)
    subject: Optional[StepPropertySourceInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SetFieldStepPropertyInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SetFieldStepPropertyInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SetFieldStepPropertyInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .set_field_step_property_input_kind import SetFieldStepPropertyInput_kind
        from .step_property_source_input import StepPropertySourceInput

        from .set_field_step_property_input_kind import SetFieldStepPropertyInput_kind
        from .step_property_source_input import StepPropertySourceInput

        fields: dict[str, Callable[[Any], None]] = {
            "key": lambda n : setattr(self, 'key', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SetFieldStepPropertyInput_kind)),
            "subject": lambda n : setattr(self, 'subject', n.get_object_value(StepPropertySourceInput)),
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
        writer.write_str_value("key", self.key)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("subject", self.subject)
    

