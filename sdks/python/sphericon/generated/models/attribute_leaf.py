from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .attribute_leaf_kind import AttributeLeaf_kind
    from .attribute_test import AttributeTest
    from .contact_attribute import ContactAttribute

@dataclass
class AttributeLeaf(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of a Contact's text attribute
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The attribute tested. A Contact holds a `country` as its ISO 3166-1 alpha-2 code (`DE`), a`locale` as a language tag (`en-US`), a `time_zone` as an IANA name (`Europe/Berlin`) and a `phone`as an E.164 number (`+4930123456`).
    attribute: Optional[ContactAttribute] = None
    # The kind property
    kind: Optional[AttributeLeaf_kind] = None
    # What it asks of the attribute
    test: Optional[AttributeTest] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AttributeLeaf:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AttributeLeaf
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AttributeLeaf()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .attribute_leaf_kind import AttributeLeaf_kind
        from .attribute_test import AttributeTest
        from .contact_attribute import ContactAttribute

        from .attribute_leaf_kind import AttributeLeaf_kind
        from .attribute_test import AttributeTest
        from .contact_attribute import ContactAttribute

        fields: dict[str, Callable[[Any], None]] = {
            "attribute": lambda n : setattr(self, 'attribute', n.get_enum_value(ContactAttribute)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AttributeLeaf_kind)),
            "test": lambda n : setattr(self, 'test', n.get_object_value(AttributeTest)),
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
        writer.write_enum_value("attribute", self.attribute)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("test", self.test)
        writer.write_additional_data_value(self.additional_data)
    

