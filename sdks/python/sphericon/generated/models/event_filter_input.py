from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .condition_combinator import ConditionCombinator
    from .event_filter_input_kind import EventFilterInput_kind
    from .event_filter_node_input import EventFilterNodeInput

@dataclass
class EventFilterInput(BackedModel, Parsable):
    """
    An Event matcher's filter (ADR 0133): the tests of the Event's own properties it holds. Aproperty the Event lacks, or holds with another type, fails its test, so a `not` over it holds.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # How the entries combine
    combinator: Optional[ConditionCombinator] = None
    # The group's tests and nested groups
    entries: Optional[list[EventFilterNodeInput]] = None
    # The kind property
    kind: Optional[EventFilterInput_kind] = None
    # Negate the whole group
    not_: Optional[bool] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventFilterInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventFilterInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EventFilterInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .condition_combinator import ConditionCombinator
        from .event_filter_input_kind import EventFilterInput_kind
        from .event_filter_node_input import EventFilterNodeInput

        from .condition_combinator import ConditionCombinator
        from .event_filter_input_kind import EventFilterInput_kind
        from .event_filter_node_input import EventFilterNodeInput

        fields: dict[str, Callable[[Any], None]] = {
            "combinator": lambda n : setattr(self, 'combinator', n.get_enum_value(ConditionCombinator)),
            "entries": lambda n : setattr(self, 'entries', n.get_collection_of_object_values(EventFilterNodeInput)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(EventFilterInput_kind)),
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
    

