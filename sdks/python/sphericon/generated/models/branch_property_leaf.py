from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .branch_property_leaf_kind import BranchPropertyLeaf_kind
    from .branch_property_source import BranchPropertySource
    from .event_property_test import EventPropertyTest

@dataclass
class BranchPropertyLeaf(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of a Branch property from `of`, using a literal property key. List tests apply to the triggering or awaited Event.HTTP response properties take text, number, or presence tests.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The property's key
    key: Optional[str] = None
    # The kind property
    kind: Optional[BranchPropertyLeaf_kind] = None
    # Whose property it is
    of: Optional[BranchPropertySource] = None
    # What it asks of the property's value
    test: Optional[EventPropertyTest] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BranchPropertyLeaf:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BranchPropertyLeaf
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BranchPropertyLeaf()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .branch_property_leaf_kind import BranchPropertyLeaf_kind
        from .branch_property_source import BranchPropertySource
        from .event_property_test import EventPropertyTest

        from .branch_property_leaf_kind import BranchPropertyLeaf_kind
        from .branch_property_source import BranchPropertySource
        from .event_property_test import EventPropertyTest

        fields: dict[str, Callable[[Any], None]] = {
            "key": lambda n : setattr(self, 'key', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(BranchPropertyLeaf_kind)),
            "of": lambda n : setattr(self, 'of', n.get_object_value(BranchPropertySource)),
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
    

