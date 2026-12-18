from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_start_selection_input import AutomationStartSelectionInput
    from .entry_policy import EntryPolicy
    from .event_filter_input import EventFilterInput
    from .event_trigger_input_kind import EventTriggerInput_kind

@dataclass
class EventTriggerInput(BackedModel, Parsable):
    """
    A Trigger that enrolls a Contact on an Event (ADR 0133), as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Under `again`, the least time in hours from the beginning of a contact's previous enrollmentto the next, at least one; omitted is one
    cooldown_hours: Optional[int] = 1
    from .entry_policy import EntryPolicy

    # Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule's enroll action; omitted is `once`
    entry_policy: Optional[EntryPolicy] = EntryPolicy("once")
    # The Enrollment key (ADR 0165): the name of a property of the triggering Event, such as`order_id`, by whose value a contact may have several active enrollments at once, one pervalue; a property name, checked for form only, and trimmed. Omitted or blank, a contact has oneactive enrollment.
    enrollment_key: Optional[str] = None
    # The tests of the Event's own properties it must pass; omitted, every Event of the actionenrolls. Equality tests of `tag` on contact.tagged and contact.untagged must name a Tag ofthe Workspace. Equality tests of `customFieldKey` on contact.field_changed must name aCustom field of the Workspace. On a message's sent, delivery and engagement Events it mayname the Broadcast or Automation thatsent the message (`sentBy`).
    filter: Optional[EventFilterInput] = None
    # The kind property
    kind: Optional[EventTriggerInput_kind] = None
    # The selected System or customer Event, as a request writes it.
    selection: Optional[AutomationStartSelectionInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventTriggerInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventTriggerInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EventTriggerInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_start_selection_input import AutomationStartSelectionInput
        from .entry_policy import EntryPolicy
        from .event_filter_input import EventFilterInput
        from .event_trigger_input_kind import EventTriggerInput_kind

        from .automation_start_selection_input import AutomationStartSelectionInput
        from .entry_policy import EntryPolicy
        from .event_filter_input import EventFilterInput
        from .event_trigger_input_kind import EventTriggerInput_kind

        fields: dict[str, Callable[[Any], None]] = {
            "cooldownHours": lambda n : setattr(self, 'cooldown_hours', n.get_int_value()),
            "enrollmentKey": lambda n : setattr(self, 'enrollment_key', n.get_str_value()),
            "entryPolicy": lambda n : setattr(self, 'entry_policy', n.get_enum_value(EntryPolicy)),
            "filter": lambda n : setattr(self, 'filter', n.get_object_value(EventFilterInput)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(EventTriggerInput_kind)),
            "selection": lambda n : setattr(self, 'selection', n.get_object_value(AutomationStartSelectionInput)),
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
    

