from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .element_property_leaf_kind import ElementPropertyLeaf_kind
    from .property_test import PropertyTest

@dataclass
class ElementPropertyLeaf(AdditionalDataHolder, BackedModel, Parsable):
    """
    A scalar test of the current list element. Omitting the key tests the element itself.Providing a key tests that literal key on an object element.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The key property
    key: Optional[str] = None
    # The kind property
    kind: Optional[ElementPropertyLeaf_kind] = None
    # What a property test asks of the property's value, by `kind`. A key the Event lacks failsevery test; a text test fails on a value that is not text; set holds for a text value and notSetfor an explicit null.
    test: Optional[PropertyTest] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ElementPropertyLeaf:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ElementPropertyLeaf
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ElementPropertyLeaf()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .element_property_leaf_kind import ElementPropertyLeaf_kind
        from .property_test import PropertyTest

        from .element_property_leaf_kind import ElementPropertyLeaf_kind
        from .property_test import PropertyTest

        fields: dict[str, Callable[[Any], None]] = {
            "key": lambda n : setattr(self, 'key', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(ElementPropertyLeaf_kind)),
            "test": lambda n : setattr(self, 'test', n.get_object_value(PropertyTest)),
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
        writer.write_object_value("test", self.test)
        writer.write_additional_data_value(self.additional_data)
    

