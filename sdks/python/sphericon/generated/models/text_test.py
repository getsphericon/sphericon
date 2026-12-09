from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .text_operator import TextOperator
    from .text_test_kind import TextTest_kind

@dataclass
class TextTest(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of a text value. On a Contact attribute or an Event's property, contains is acase-insensitive substring. On a Custom field, contains holds when the field's value is a listthat holds `value`, and a number or boolean field's eq and neq compare the text of its value.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The kind property
    kind: Optional[TextTest_kind] = None
    # How the value compares
    operator: Optional[TextOperator] = None
    # The text compared with
    value: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TextTest:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TextTest
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TextTest()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .text_operator import TextOperator
        from .text_test_kind import TextTest_kind

        from .text_operator import TextOperator
        from .text_test_kind import TextTest_kind

        fields: dict[str, Callable[[Any], None]] = {
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(TextTest_kind)),
            "operator": lambda n : setattr(self, 'operator', n.get_enum_value(TextOperator)),
            "value": lambda n : setattr(self, 'value', n.get_str_value()),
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
        writer.write_enum_value("kind", self.kind)
        writer.write_enum_value("operator", self.operator)
        writer.write_str_value("value", self.value)
        writer.write_additional_data_value(self.additional_data)
    

