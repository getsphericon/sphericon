from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class AutomationResultsPoint(AdditionalDataHolder, BackedModel, Parsable):
    """
    One step of an automation's results: a Report day, or in a period longer than 92 days a week fromMonday, of which the first and the last may be cut by the period
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Enrollments that walked every step and ended in it
    completed: Optional[int] = None
    # Enrollments that began: their triggering Event occurred in it
    entered: Optional[int] = None
    # Enrollments that left early in it, for example after a matching exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
    exited: Optional[int] = None
    # Enrollments that ended in it on a step that failed
    failed: Optional[int] = None
    # The first Report day, `YYYY-MM-DD`
    from_: Optional[str] = None
    # Enrollments that ended in it because their goal event was recorded
    goal_reached: Optional[int] = None
    # The last Report day, included
    to: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationResultsPoint:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationResultsPoint
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationResultsPoint()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "completed": lambda n : setattr(self, 'completed', n.get_int_value()),
            "entered": lambda n : setattr(self, 'entered', n.get_int_value()),
            "exited": lambda n : setattr(self, 'exited', n.get_int_value()),
            "failed": lambda n : setattr(self, 'failed', n.get_int_value()),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "goalReached": lambda n : setattr(self, 'goal_reached', n.get_int_value()),
            "to": lambda n : setattr(self, 'to', n.get_str_value()),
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
        writer.write_int_value("completed", self.completed)
        writer.write_int_value("entered", self.entered)
        writer.write_int_value("exited", self.exited)
        writer.write_int_value("failed", self.failed)
        writer.write_str_value("from", self.from_)
        writer.write_int_value("goalReached", self.goal_reached)
        writer.write_str_value("to", self.to)
        writer.write_additional_data_value(self.additional_data)
    

