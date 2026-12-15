from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .set_field_step_property_kind import SetFieldStepProperty_kind
    from .step_property_source import StepPropertySource

@dataclass
class SetFieldStepProperty(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Set field Step that copies one property of an Event: whose it is in `subject`, its key in a field of its own, so a key holding a dot is one key. `trigger` is the Event the Enrollment began with. `awaited` is the Event the Wait for event it names arrived on, which must be one that can come before the Step; where the Enrollment keeps no copy of it (the wait timed out), the Step is skipped with `no_property`, as it is where the Event lacks the property.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The property's key
    key: Optional[str] = None
    # The kind property
    kind: Optional[SetFieldStepProperty_kind] = None
    # Whose property it is
    subject: Optional[StepPropertySource] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SetFieldStepProperty:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SetFieldStepProperty
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SetFieldStepProperty()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .set_field_step_property_kind import SetFieldStepProperty_kind
        from .step_property_source import StepPropertySource

        from .set_field_step_property_kind import SetFieldStepProperty_kind
        from .step_property_source import StepPropertySource

        fields: dict[str, Callable[[Any], None]] = {
            "key": lambda n : setattr(self, 'key', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SetFieldStepProperty_kind)),
            "subject": lambda n : setattr(self, 'subject', n.get_object_value(StepPropertySource)),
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
        writer.write_additional_data_value(self.additional_data)
    

