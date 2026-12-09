from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .automation_path import AutomationPath
    from .wait_for_event_awaits import WaitForEventAwaits
    from .wait_for_event_step_type import WaitForEventStep_type

@dataclass
class WaitForEventStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step that holds the Enrollment until what it awaits arrives or its timeout passes (ADR0124), then takes `arrived` or `timedOut`, or `unknown` when it waits for an open or a clickthat it cannot know of; the paths rejoin at the Step after it. An Event counts when one of itsmatchers matches it, its Condition, if any, holds for the Contact, and it is the Contact's,occurred at or after the moment the Enrollment reached the Step and no later than the timeout, andis neither a machine open or click, loaded history nor the Event thatbegan the Enrollment. One that occurred within the window but was recorded late is taken at thetimeout. An Event an exit or the goal matches ends the Enrollment instead.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The path taken when what the Step awaits arrives in time
    arrived: Optional[AutomationPath] = None
    # What the Step waits for
    awaits: Optional[WaitForEventAwaits] = None
    # The Step's id
    id: Optional[UUID] = None
    # The Step's name, fixed when it is created
    name: Optional[str] = None
    # The path taken when the timeout passes first
    timed_out: Optional[AutomationPath] = None
    # How long the Step waits, in seconds from the moment the Enrollment reaches it
    timeout_seconds: Optional[int] = None
    # The type property
    type: Optional[WaitForEventStep_type] = None
    # The path taken when the Step waits for an open or a click (`message`) and cannot know whetherone happened; never present when it waits for an Event
    unknown: Optional[AutomationPath] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitForEventStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitForEventStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WaitForEventStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_path import AutomationPath
        from .wait_for_event_awaits import WaitForEventAwaits
        from .wait_for_event_step_type import WaitForEventStep_type

        from .automation_path import AutomationPath
        from .wait_for_event_awaits import WaitForEventAwaits
        from .wait_for_event_step_type import WaitForEventStep_type

        fields: dict[str, Callable[[Any], None]] = {
            "arrived": lambda n : setattr(self, 'arrived', n.get_object_value(AutomationPath)),
            "awaits": lambda n : setattr(self, 'awaits', n.get_object_value(WaitForEventAwaits)),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "timedOut": lambda n : setattr(self, 'timed_out', n.get_object_value(AutomationPath)),
            "timeoutSeconds": lambda n : setattr(self, 'timeout_seconds', n.get_int_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(WaitForEventStep_type)),
            "unknown": lambda n : setattr(self, 'unknown', n.get_object_value(AutomationPath)),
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
        writer.write_additional_data_value(self.additional_data)
    

