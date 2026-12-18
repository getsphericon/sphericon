from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_exit_selection import AutomationExitSelection
    from .event_filter import EventFilter

@dataclass
class AutomationExitMatcher(AdditionalDataHolder, BackedModel, Parsable):
    """
    An Event matcher that exits an Automation Enrollment.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # For email.unsubscribed, require the source opted out of to cover this Automation'smarketing email. Use true to match this Automation, its Topic, or all marketing email.
    covers_automation_email: Optional[bool] = None
    # An Event matcher's filter (ADR 0133): the tests of the Event's own properties it holds. Aproperty the Event lacks, or holds with another type, fails its test, so a `not` over it holds.
    filter: Optional[EventFilter] = None
    # The selection property
    selection: Optional[AutomationExitSelection] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationExitMatcher:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationExitMatcher
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationExitMatcher()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_exit_selection import AutomationExitSelection
        from .event_filter import EventFilter

        from .automation_exit_selection import AutomationExitSelection
        from .event_filter import EventFilter

        fields: dict[str, Callable[[Any], None]] = {
            "coversAutomationEmail": lambda n : setattr(self, 'covers_automation_email', n.get_bool_value()),
            "filter": lambda n : setattr(self, 'filter', n.get_object_value(EventFilter)),
            "selection": lambda n : setattr(self, 'selection', n.get_object_value(AutomationExitSelection)),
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
        writer.write_bool_value("coversAutomationEmail", self.covers_automation_email)
        writer.write_object_value("filter", self.filter)
        writer.write_object_value("selection", self.selection)
        writer.write_additional_data_value(self.additional_data)
    

