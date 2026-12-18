from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_start_selection import AutomationStartSelection
    from .entry_policy import EntryPolicy
    from .event_filter import EventFilter
    from .event_trigger_kind import EventTrigger_kind

@dataclass
class EventTrigger(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Trigger that enrolls a Contact on an Event (ADR 0133): its action, and an optional filter onthat Event's own properties, so `order.completed` where `status` is `paid` starts on paid ordersonly. An Event that fails the filter is no entry: it enrolls no one and is not a skipped entry.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Under `again`, the least time in hours from the beginning of a contact's previous enrollmentto the next; an entry sooner is skipped as `cooldown`
    cooldown_hours: Optional[int] = None
    # The Enrollment key (ADR 0165): a property of the triggering Event, such as `order_id`, bywhose value a contact may have several active enrollments at once, one per value; the entrypolicy and the cooldown count per value. An Event without the property enrolls no one and isskipped as `no_enrollment_key`; a contact has at most 10 active enrollments and 10 begun in aday, past which an entry is skipped as `enrollment_ceiling`. An exit or goal Event carrying theproperty ends only the enrollment of its value. Empty, a contact has one active enrollment.
    enrollment_key: Optional[str] = None
    # Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule's enroll action
    entry_policy: Optional[EntryPolicy] = None
    # The tests of the Event's own properties it must pass; absent, every Event of the actionenrolls. Equality tests of `tag` on contact.tagged and contact.untagged must name a Tag ofthe Workspace. Equality tests of `customFieldKey` on contact.field_changed must name aCustom field of the Workspace. On a message's sent, delivery and engagement Events it mayname the Broadcast or Automation thatsent the message (`sentBy`).
    filter: Optional[EventFilter] = None
    # The kind property
    kind: Optional[EventTrigger_kind] = None
    # The System or customer Event that starts an Automation.
    selection: Optional[AutomationStartSelection] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventTrigger:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventTrigger
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EventTrigger()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_start_selection import AutomationStartSelection
        from .entry_policy import EntryPolicy
        from .event_filter import EventFilter
        from .event_trigger_kind import EventTrigger_kind

        from .automation_start_selection import AutomationStartSelection
        from .entry_policy import EntryPolicy
        from .event_filter import EventFilter
        from .event_trigger_kind import EventTrigger_kind

        fields: dict[str, Callable[[Any], None]] = {
            "cooldownHours": lambda n : setattr(self, 'cooldown_hours', n.get_int_value()),
            "enrollmentKey": lambda n : setattr(self, 'enrollment_key', n.get_str_value()),
            "entryPolicy": lambda n : setattr(self, 'entry_policy', n.get_enum_value(EntryPolicy)),
            "filter": lambda n : setattr(self, 'filter', n.get_object_value(EventFilter)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(EventTrigger_kind)),
            "selection": lambda n : setattr(self, 'selection', n.get_object_value(AutomationStartSelection)),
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
        writer.write_int_value("cooldownHours", self.cooldown_hours)
        writer.write_str_value("enrollmentKey", self.enrollment_key)
        writer.write_enum_value("entryPolicy", self.entry_policy)
        writer.write_object_value("filter", self.filter)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("selection", self.selection)
        writer.write_additional_data_value(self.additional_data)
    

