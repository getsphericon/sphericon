from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .set_field_action_type import SetFieldAction_type
    from .set_field_value import SetFieldValue

@dataclass
class SetFieldAction(AdditionalDataHolder, BackedModel, Parsable):
    """
    An Action that gives one Custom field of the Contact a value, or clears it. It never creates aCustom field and never writes a core attribute.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Custom field's key, one of the Workspace's catalogue
    field: Optional[str] = None
    # The type property
    type: Optional[SetFieldAction_type] = None
    # What it writes
    value: Optional[SetFieldValue] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SetFieldAction:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SetFieldAction
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SetFieldAction()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .set_field_action_type import SetFieldAction_type
        from .set_field_value import SetFieldValue

        from .set_field_action_type import SetFieldAction_type
        from .set_field_value import SetFieldValue

        fields: dict[str, Callable[[Any], None]] = {
            "field": lambda n : setattr(self, 'field', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(SetFieldAction_type)),
            "value": lambda n : setattr(self, 'value', n.get_object_value(SetFieldValue)),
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
        writer.write_str_value("field", self.field)
        writer.write_enum_value("type", self.type)
        writer.write_object_value("value", self.value)
        writer.write_additional_data_value(self.additional_data)
    

