from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .automation_path_input import AutomationPathInput
    from .wait_for_event_awaits_input import WaitForEventAwaitsInput
    from .wait_for_event_step_input_type import WaitForEventStepInput_type

@dataclass
class WaitForEventStepInput(BackedModel, Parsable):
    """
    A Wait for event, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The path taken when what the Step awaits arrives in time
    arrived: Optional[AutomationPathInput] = None
    # What the Step waits for
    awaits: Optional[WaitForEventAwaitsInput] = None
    # The Step's id; omitted, the Step is given one. A Step saved before keeps its name: send itsid back, since a save that gives a name another Step id of the Automation holds, in anyversion, is refused, naming the Step.
    id: Optional[UUID] = None
    # The Step's name, fixed when it is created: a save that renames the Step, or gives two Wait forevent Steps of the Automation the same name, is refused, naming the Step
    name: Optional[str] = None
    # The path taken when the timeout passes first
    timed_out: Optional[AutomationPathInput] = None
    # How long the Step waits, in seconds, as a wait's delay is: at least one
    timeout_seconds: Optional[int] = None
    # The type property
    type: Optional[WaitForEventStepInput_type] = None
    # The path taken when the Step waits for an open or a click (`message`) and cannot know whetherone happened. Publish refuses a Wait for event on a message without it, and a save refuses iton a Wait for event on an Event.
    unknown: Optional[AutomationPathInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitForEventStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitForEventStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WaitForEventStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_path_input import AutomationPathInput
        from .wait_for_event_awaits_input import WaitForEventAwaitsInput
        from .wait_for_event_step_input_type import WaitForEventStepInput_type

        from .automation_path_input import AutomationPathInput
        from .wait_for_event_awaits_input import WaitForEventAwaitsInput
        from .wait_for_event_step_input_type import WaitForEventStepInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "arrived": lambda n : setattr(self, 'arrived', n.get_object_value(AutomationPathInput)),
            "awaits": lambda n : setattr(self, 'awaits', n.get_object_value(WaitForEventAwaitsInput)),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "timedOut": lambda n : setattr(self, 'timed_out', n.get_object_value(AutomationPathInput)),
            "timeoutSeconds": lambda n : setattr(self, 'timeout_seconds', n.get_int_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(WaitForEventStepInput_type)),
            "unknown": lambda n : setattr(self, 'unknown', n.get_object_value(AutomationPathInput)),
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
        writer.write_object_value("arrived", self.arrived)
        writer.write_object_value("awaits", self.awaits)
        writer.write_uuid_value("id", self.id)
        writer.write_str_value("name", self.name)
        writer.write_object_value("timedOut", self.timed_out)
        writer.write_int_value("timeoutSeconds", self.timeout_seconds)
        writer.write_enum_value("type", self.type)
        writer.write_object_value("unknown", self.unknown)
    

