from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .number_operator import NumberOperator
    from .number_test_kind import NumberTest_kind

@dataclass
class NumberTest(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of a number. A missing value, or one that is not a number (text, a boolean, null, alist), fails it.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The kind property
    kind: Optional[NumberTest_kind] = None
    # How the value compares
    operator: Optional[NumberOperator] = None
    # The number compared with
    value: Optional[float] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> NumberTest:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: NumberTest
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return NumberTest()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .number_operator import NumberOperator
        from .number_test_kind import NumberTest_kind

        from .number_operator import NumberOperator
        from .number_test_kind import NumberTest_kind

        fields: dict[str, Callable[[Any], None]] = {
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(NumberTest_kind)),
            "operator": lambda n : setattr(self, 'operator', n.get_enum_value(NumberOperator)),
            "value": lambda n : setattr(self, 'value', n.get_float_value()),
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
        writer.write_float_value("value", self.value)
        writer.write_additional_data_value(self.additional_data)
    

