from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .set_field_step_type import SetFieldStep_type
    from .set_field_step_value import SetFieldStepValue

@dataclass
class SetFieldStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step that gives one Custom field of the Contact a value, or clears it, as the Enrollment goes on to its next Step (ADR 0125). It is a Rule's Set field Action with the Step's id beside it. It never creates a Custom field and never writes a core attribute. The write is the `system` actor's and records `contact.field_changed` only when the value changes. Where the source (the `event` the Enrollment began with, the Event a Wait for event arrived on, or the body an earlier HTTP step kept) lacks the property, the Step is skipped with `no_property`; where the field's type does not read the value, with `type_mismatch`; where the field is gone from the catalogue or changed type since the version was published, with `no_field`. The Enrollment goes on in every case.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Custom field's key, one of the Workspace's catalogue
    field: Optional[str] = None
    # The Step's id
    id: Optional[UUID] = None
    # The type property
    type: Optional[SetFieldStep_type] = None
    # What it writes
    value: Optional[SetFieldStepValue] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SetFieldStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SetFieldStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SetFieldStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .set_field_step_type import SetFieldStep_type
        from .set_field_step_value import SetFieldStepValue

        from .set_field_step_type import SetFieldStep_type
        from .set_field_step_value import SetFieldStepValue

        fields: dict[str, Callable[[Any], None]] = {
            "field": lambda n : setattr(self, 'field', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(SetFieldStep_type)),
            "value": lambda n : setattr(self, 'value', n.get_object_value(SetFieldStepValue)),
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
        writer.write_uuid_value("id", self.id)
        writer.write_enum_value("type", self.type)
        writer.write_object_value("value", self.value)
        writer.write_additional_data_value(self.additional_data)
    

