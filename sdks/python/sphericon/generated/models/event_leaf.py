from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_count_operator import EventCountOperator
    from .event_count_selection import EventCountSelection
    from .event_filter import EventFilter
    from .event_leaf_kind import EventLeaf_kind

@dataclass
class EventLeaf(AdditionalDataHolder, BackedModel, Parsable):
    """
    A count of how many times a Contact performed an Event action, over all time or within thelast `withinDays` days, of the Events that pass its `filter` (ADR 0153). Performed is atLeast 1,not performed is atMost 0; "exactly" is a group of both. Engagement Events made by software(machine opens and clicks) are not counted. All time is every Event the Contact ever recorded(ADR 0215).
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Count only the Events whose properties pass these tests, as an Event matcher's filter does;absent, every Event of the action counts. On a message's sent, delivery and engagement Eventsit may name the Broadcast or Automation that sent the message (`sentBy`). The `tag` ofcontact.tagged and contact.untagged and the `customFieldKey` of contact.field_changed, tested by eq or neq,name a Tag or Custom field, which is then kept from removal while the Condition names it.
    filter: Optional[EventFilter] = None
    # The kind property
    kind: Optional[EventLeaf_kind] = None
    # How the count is bounded
    operator: Optional[EventCountOperator] = None
    # The Event action and applicable Channels counted
    selection: Optional[EventCountSelection] = None
    # The bound: atLeast takes 1 or more, atMost 0 or more
    times: Optional[int] = None
    # Count only the Events of the last this many days; absent counts all time
    within_days: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventLeaf:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventLeaf
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EventLeaf()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_count_operator import EventCountOperator
        from .event_count_selection import EventCountSelection
        from .event_filter import EventFilter
        from .event_leaf_kind import EventLeaf_kind

        from .event_count_operator import EventCountOperator
        from .event_count_selection import EventCountSelection
        from .event_filter import EventFilter
        from .event_leaf_kind import EventLeaf_kind

        fields: dict[str, Callable[[Any], None]] = {
            "filter": lambda n : setattr(self, 'filter', n.get_object_value(EventFilter)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(EventLeaf_kind)),
            "operator": lambda n : setattr(self, 'operator', n.get_enum_value(EventCountOperator)),
            "selection": lambda n : setattr(self, 'selection', n.get_object_value(EventCountSelection)),
            "times": lambda n : setattr(self, 'times', n.get_int_value()),
            "withinDays": lambda n : setattr(self, 'within_days', n.get_int_value()),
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
        writer.write_object_value("filter", self.filter)
        writer.write_enum_value("kind", self.kind)
        writer.write_enum_value("operator", self.operator)
        writer.write_object_value("selection", self.selection)
        writer.write_int_value("times", self.times)
        writer.write_int_value("withinDays", self.within_days)
        writer.write_additional_data_value(self.additional_data)
    

