from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .condition_combinator import ConditionCombinator
    from .wait_for_event_condition_kind import WaitForEventCondition_kind
    from .wait_for_event_condition_node import WaitForEventConditionNode

@dataclass
class WaitForEventCondition(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Wait for event's Condition (ADR 0124, ADR 0180): the tree of tests the Contact, on its livedata when the awaited Event is handled, and the Event the Enrollment began with match. An Eventits matcher matches arrives only when the Condition holds; false and unknown leave theEnrollment waiting.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # How the entries combine
    combinator: Optional[ConditionCombinator] = None
    # The group's tests and nested groups
    entries: Optional[list[WaitForEventConditionNode]] = None
    # The kind property
    kind: Optional[WaitForEventCondition_kind] = None
    # Negate the whole group
    not_: Optional[bool] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitForEventCondition:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitForEventCondition
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WaitForEventCondition()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .condition_combinator import ConditionCombinator
        from .wait_for_event_condition_kind import WaitForEventCondition_kind
        from .wait_for_event_condition_node import WaitForEventConditionNode

        from .condition_combinator import ConditionCombinator
        from .wait_for_event_condition_kind import WaitForEventCondition_kind
        from .wait_for_event_condition_node import WaitForEventConditionNode

        fields: dict[str, Callable[[Any], None]] = {
            "combinator": lambda n : setattr(self, 'combinator', n.get_enum_value(ConditionCombinator)),
            "entries": lambda n : setattr(self, 'entries', n.get_collection_of_object_values(WaitForEventConditionNode)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(WaitForEventCondition_kind)),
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
        writer.write_additional_data_value(self.additional_data)
    

