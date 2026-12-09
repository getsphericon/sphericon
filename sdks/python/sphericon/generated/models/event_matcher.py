from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_filter import EventFilter

@dataclass
class EventMatcher(AdditionalDataHolder, BackedModel, Parsable):
    """
    An Event matcher that ends an enrollment or that a Wait for event awaits (ADR 0133): an action,and an optional filter on that Event's own properties, so `order.closed` where `status` is `cancelled` exits and the same actionwhere `status` is `paid` reaches the goal. The Event that began the enrollment never ends it.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Event action (e.g. "plan_downgraded", "contact.tagged"). Any customer action; of theemail events only opened, clicked and unsubscribed.
    action: Optional[str] = None
    # The tests of the Event's own properties it must pass; absent, every Event of the actionmatches. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message's sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
    filter: Optional[EventFilter] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventMatcher:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventMatcher
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EventMatcher()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_filter import EventFilter

        from .event_filter import EventFilter

        fields: dict[str, Callable[[Any], None]] = {
            "action": lambda n : setattr(self, 'action', n.get_str_value()),
            "filter": lambda n : setattr(self, 'filter', n.get_object_value(EventFilter)),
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
        writer.write_str_value("action", self.action)
        writer.write_object_value("filter", self.filter)
        writer.write_additional_data_value(self.additional_data)
    

