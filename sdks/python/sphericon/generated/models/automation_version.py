from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_exit_matcher import AutomationExitMatcher
    from .automation_path import AutomationPath
    from .automation_structural_warning import AutomationStructuralWarning
    from .automation_trigger import AutomationTrigger
    from .event_matcher import EventMatcher

@dataclass
class AutomationVersion(AdditionalDataHolder, BackedModel, Parsable):
    """
    One version of an automation's definition: what publishing makes it do (ADR 0065)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Event matchers that end an active enrollment early, as exited. Only an Event thatoccurred once the enrollment began counts; machine opens and clicks never do.
    exit_events: Optional[list[AutomationExitMatcher]] = None
    # The Event matcher that ends an active enrollment as goal_reached; an Event that matches it andan exit reaches the goal. Null when there is none.
    goal_event: Optional[EventMatcher] = None
    # 1 for the first version, plus one per version after it
    number: Optional[int] = None
    # The version's Steps: its root path
    steps: Optional[AutomationPath] = None
    # Structural warnings of this exact definition. A warning alone never blocks Publish.
    structural_warnings: Optional[list[AutomationStructuralWarning]] = None
    # What enrolls a contact
    trigger: Optional[AutomationTrigger] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationVersion:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationVersion
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationVersion()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_exit_matcher import AutomationExitMatcher
        from .automation_path import AutomationPath
        from .automation_structural_warning import AutomationStructuralWarning
        from .automation_trigger import AutomationTrigger
        from .event_matcher import EventMatcher

        from .automation_exit_matcher import AutomationExitMatcher
        from .automation_path import AutomationPath
        from .automation_structural_warning import AutomationStructuralWarning
        from .automation_trigger import AutomationTrigger
        from .event_matcher import EventMatcher

        fields: dict[str, Callable[[Any], None]] = {
            "exitEvents": lambda n : setattr(self, 'exit_events', n.get_collection_of_object_values(AutomationExitMatcher)),
            "goalEvent": lambda n : setattr(self, 'goal_event', n.get_object_value(EventMatcher)),
            "number": lambda n : setattr(self, 'number', n.get_int_value()),
            "steps": lambda n : setattr(self, 'steps', n.get_object_value(AutomationPath)),
            "structuralWarnings": lambda n : setattr(self, 'structural_warnings', n.get_collection_of_object_values(AutomationStructuralWarning)),
            "trigger": lambda n : setattr(self, 'trigger', n.get_object_value(AutomationTrigger)),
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
        writer.write_int_value("number", self.number)
        writer.write_object_value("steps", self.steps)
        writer.write_collection_of_object_values("structuralWarnings", self.structural_warnings)
        writer.write_object_value("trigger", self.trigger)
        writer.write_additional_data_value(self.additional_data)
    

