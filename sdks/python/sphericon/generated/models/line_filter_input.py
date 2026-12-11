from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .condition_combinator import ConditionCombinator
    from .line_filter_input_kind import LineFilterInput_kind
    from .line_filter_node_input import LineFilterNodeInput

@dataclass
class LineFilterInput(BackedModel, Parsable):
    """
    The filter of an `order` test (ADR 0162, ADR 0180): the Event filter's tests over the keys of oneline of an Order. An Order passes when one of its lines matches.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # How the entries combine
    combinator: Optional[ConditionCombinator] = None
    # The group's tests and nested groups
    entries: Optional[list[LineFilterNodeInput]] = None
    # The kind property
    kind: Optional[LineFilterInput_kind] = None
    # Negate the whole group
    not_: Optional[bool] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> LineFilterInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: LineFilterInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return LineFilterInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .condition_combinator import ConditionCombinator
        from .line_filter_input_kind import LineFilterInput_kind
        from .line_filter_node_input import LineFilterNodeInput

        from .condition_combinator import ConditionCombinator
        from .line_filter_input_kind import LineFilterInput_kind
        from .line_filter_node_input import LineFilterNodeInput

        fields: dict[str, Callable[[Any], None]] = {
            "combinator": lambda n : setattr(self, 'combinator', n.get_enum_value(ConditionCombinator)),
            "entries": lambda n : setattr(self, 'entries', n.get_collection_of_object_values(LineFilterNodeInput)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(LineFilterInput_kind)),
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
    

