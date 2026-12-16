from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_property_test import EventPropertyTest
    from .wait_for_event_property_leaf_kind import WaitForEventPropertyLeaf_kind
    from .wait_for_event_property_source import WaitForEventPropertySource

@dataclass
class WaitForEventPropertyLeaf(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of one property of an Event: whose it is in `of`, its key in a field of its own, so akey holding a dot is one key
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The property's key
    key: Optional[str] = None
    # The kind property
    kind: Optional[WaitForEventPropertyLeaf_kind] = None
    # Whose property it is
    of: Optional[WaitForEventPropertySource] = None
    # What it asks of the property's value
    test: Optional[EventPropertyTest] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitForEventPropertyLeaf:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitForEventPropertyLeaf
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WaitForEventPropertyLeaf()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_property_test import EventPropertyTest
        from .wait_for_event_property_leaf_kind import WaitForEventPropertyLeaf_kind
        from .wait_for_event_property_source import WaitForEventPropertySource

        from .event_property_test import EventPropertyTest
        from .wait_for_event_property_leaf_kind import WaitForEventPropertyLeaf_kind
        from .wait_for_event_property_source import WaitForEventPropertySource

        fields: dict[str, Callable[[Any], None]] = {
            "key": lambda n : setattr(self, 'key', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(WaitForEventPropertyLeaf_kind)),
            "of": lambda n : setattr(self, 'of', n.get_object_value(WaitForEventPropertySource)),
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
        writer.write_object_value("of", self.of)
        writer.write_object_value("test", self.test)
        writer.write_additional_data_value(self.additional_data)
    

