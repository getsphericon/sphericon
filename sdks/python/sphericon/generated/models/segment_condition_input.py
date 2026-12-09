from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .condition_combinator import ConditionCombinator
    from .segment_condition_input_kind import SegmentConditionInput_kind
    from .segment_condition_node_input import SegmentConditionNodeInput

@dataclass
class SegmentConditionInput(BackedModel, Parsable):
    """
    A Segment's Condition: the tree of tests a Contact matches
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # How the entries combine
    combinator: Optional[ConditionCombinator] = None
    # The group's tests and nested groups
    entries: Optional[list[SegmentConditionNodeInput]] = None
    # The kind property
    kind: Optional[SegmentConditionInput_kind] = None
    # Negate the whole group
    not_: Optional[bool] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SegmentConditionInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SegmentConditionInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SegmentConditionInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .condition_combinator import ConditionCombinator
        from .segment_condition_input_kind import SegmentConditionInput_kind
        from .segment_condition_node_input import SegmentConditionNodeInput

        from .condition_combinator import ConditionCombinator
        from .segment_condition_input_kind import SegmentConditionInput_kind
        from .segment_condition_node_input import SegmentConditionNodeInput

        fields: dict[str, Callable[[Any], None]] = {
            "combinator": lambda n : setattr(self, 'combinator', n.get_enum_value(ConditionCombinator)),
            "entries": lambda n : setattr(self, 'entries', n.get_collection_of_object_values(SegmentConditionNodeInput)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SegmentConditionInput_kind)),
            "not": lambda n : setattr(self, 'not_', n.get_bool_value()),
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
        writer.write_enum_value("combinator", self.combinator)
        writer.write_collection_of_object_values("entries", self.entries)
        writer.write_enum_value("kind", self.kind)
        writer.write_bool_value("not", self.not_)
    

