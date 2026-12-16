from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_property_test import EventPropertyTest
    from .filter_property_leaf_kind import FilterPropertyLeaf_kind

@dataclass
class FilterPropertyLeaf(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of one property of the Event or line a filter is about, its key in a field of its own,so a key holding a dot is one key. It names no subject: a filter tests the one object it isabout.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The property's key
    key: Optional[str] = None
    # The kind property
    kind: Optional[FilterPropertyLeaf_kind] = None
    # What it asks of the property's value
    test: Optional[EventPropertyTest] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> FilterPropertyLeaf:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: FilterPropertyLeaf
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return FilterPropertyLeaf()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_property_test import EventPropertyTest
        from .filter_property_leaf_kind import FilterPropertyLeaf_kind

        from .event_property_test import EventPropertyTest
        from .filter_property_leaf_kind import FilterPropertyLeaf_kind

        fields: dict[str, Callable[[Any], None]] = {
            "key": lambda n : setattr(self, 'key', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(FilterPropertyLeaf_kind)),
            "test": lambda n : setattr(self, 'test', n.get_object_value(EventPropertyTest)),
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
    

