from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_path_input import AutomationPathInput
    from .automation_trigger_input import AutomationTriggerInput
    from .event_matcher_input import EventMatcherInput
    from .update_automation_input_goal_event import UpdateAutomationInput_goalEvent

@dataclass
class UpdateAutomationInput(BackedModel, Parsable):
    """
    Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft's, else the liveversion's, and only publishing makes the draft live.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Event matchers that end an active enrollment early; replaces the list, omitted keeps it
    exit_events: Optional[list[EventMatcherInput]] = None
    # The Event matcher that ends an active enrollment as goal_reached; null removes it, omittedkeeps it
    goal_event: Optional[UpdateAutomationInput_goalEvent] = None
    # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (422).
    name: Optional[str] = None
    # The automation's `revision` the edit was made on (ADR 0119): the one it was read with
    revision: Optional[int] = None
    # The version's Steps: its root path
    steps: Optional[AutomationPathInput] = None
    # What enrolls a contact; replaces the Trigger, its filter, entry policy, cooldown andEnrollment key with it, and omitted keeps it
    trigger: Optional[AutomationTriggerInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpdateAutomationInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpdateAutomationInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return UpdateAutomationInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_path_input import AutomationPathInput
        from .automation_trigger_input import AutomationTriggerInput
        from .event_matcher_input import EventMatcherInput
        from .update_automation_input_goal_event import UpdateAutomationInput_goalEvent

        from .automation_path_input import AutomationPathInput
        from .automation_trigger_input import AutomationTriggerInput
        from .event_matcher_input import EventMatcherInput
        from .update_automation_input_goal_event import UpdateAutomationInput_goalEvent

        fields: dict[str, Callable[[Any], None]] = {
            "exitEvents": lambda n : setattr(self, 'exit_events', n.get_collection_of_object_values(EventMatcherInput)),
            "goalEvent": lambda n : setattr(self, 'goal_event', n.get_object_value(UpdateAutomationInput_goalEvent)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "steps": lambda n : setattr(self, 'steps', n.get_object_value(AutomationPathInput)),
            "trigger": lambda n : setattr(self, 'trigger', n.get_object_value(AutomationTriggerInput)),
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
        writer.write_collection_of_object_values("exitEvents", self.exit_events)
        writer.write_object_value("goalEvent", self.goal_event)
        writer.write_str_value("name", self.name)
        writer.write_int_value("revision", self.revision)
        writer.write_object_value("steps", self.steps)
        writer.write_object_value("trigger", self.trigger)
    

