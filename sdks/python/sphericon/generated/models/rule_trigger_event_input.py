from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_filter_input import EventFilterInput
    from .rule_event_selection_input import RuleEventSelectionInput

@dataclass
class RuleTriggerEventInput(BackedModel, Parsable):
    """
    One Event that can fire a Rule, as a request writes it.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # An Event matcher's filter (ADR 0133): the tests of the Event's own properties it holds. Aproperty the Event lacks, or holds with another type, fails its test, so a `not` over it holds.
    filter: Optional[EventFilterInput] = None
    # The selection property
    selection: Optional[RuleEventSelectionInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RuleTriggerEventInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RuleTriggerEventInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RuleTriggerEventInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_filter_input import EventFilterInput
        from .rule_event_selection_input import RuleEventSelectionInput

        from .event_filter_input import EventFilterInput
        from .rule_event_selection_input import RuleEventSelectionInput

        fields: dict[str, Callable[[Any], None]] = {
            "filter": lambda n : setattr(self, 'filter', n.get_object_value(EventFilterInput)),
            "selection": lambda n : setattr(self, 'selection', n.get_object_value(RuleEventSelectionInput)),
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
        writer.write_object_value("selection", self.selection)
    

