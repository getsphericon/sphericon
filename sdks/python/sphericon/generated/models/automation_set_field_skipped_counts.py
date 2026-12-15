from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class AutomationSetFieldSkippedCounts(AdditionalDataHolder, BackedModel, Parsable):
    """
    How many times a Set field step was skipped, by reason
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The field is gone from the catalogue, or its type changed since the version was published
    no_field: Optional[int] = None
    # The `event` the Enrollment began with lacked the property
    no_property: Optional[int] = None
    # The field's type does not read the value copied
    type_mismatch: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationSetFieldSkippedCounts:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationSetFieldSkippedCounts
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationSetFieldSkippedCounts()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "noField": lambda n : setattr(self, 'no_field', n.get_int_value()),
            "noProperty": lambda n : setattr(self, 'no_property', n.get_int_value()),
            "typeMismatch": lambda n : setattr(self, 'type_mismatch', n.get_int_value()),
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
        writer.write_int_value("noField", self.no_field)
        writer.write_int_value("noProperty", self.no_property)
        writer.write_int_value("typeMismatch", self.type_mismatch)
        writer.write_additional_data_value(self.additional_data)
    

