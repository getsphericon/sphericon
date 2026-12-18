from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .awaited_event_kind import AwaitedEvent_kind
    from .wait_event_matcher import WaitEventMatcher
    from .wait_for_event_condition import WaitForEventCondition

@dataclass
class AwaitedEvent(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Wait for event waits for an Event one of its Event matchers matches, on the Contact itsCondition, if any, holds for (ADR 0124, ADR 0180)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The tests the Contact and the Event the Enrollment began with must pass when the Event ishandled; absent, every matching Event arrives
    condition: Optional[WaitForEventCondition] = None
    # The kind property
    kind: Optional[AwaitedEvent_kind] = None
    # The Event matchers it waits for: an Event of a matcher's action whose properties pass itsfilter
    matchers: Optional[list[WaitEventMatcher]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AwaitedEvent:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AwaitedEvent
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AwaitedEvent()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .awaited_event_kind import AwaitedEvent_kind
        from .wait_event_matcher import WaitEventMatcher
        from .wait_for_event_condition import WaitForEventCondition

        from .awaited_event_kind import AwaitedEvent_kind
        from .wait_event_matcher import WaitEventMatcher
        from .wait_for_event_condition import WaitForEventCondition

        fields: dict[str, Callable[[Any], None]] = {
            "condition": lambda n : setattr(self, 'condition', n.get_object_value(WaitForEventCondition)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AwaitedEvent_kind)),
            "matchers": lambda n : setattr(self, 'matchers', n.get_collection_of_object_values(WaitEventMatcher)),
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
        writer.write_object_value("condition", self.condition)
        writer.write_enum_value("kind", self.kind)
        writer.write_collection_of_object_values("matchers", self.matchers)
        writer.write_additional_data_value(self.additional_data)
    

