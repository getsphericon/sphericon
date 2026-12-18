from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .awaited_event_input_kind import AwaitedEventInput_kind
    from .wait_event_matcher_input import WaitEventMatcherInput
    from .wait_for_event_condition_input import WaitForEventConditionInput

@dataclass
class AwaitedEventInput(BackedModel, Parsable):
    """
    A Wait for event waits for an Event one of its Event matchers matches, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The tests the Contact and the Event the Enrollment began with must pass when the Event ishandled, read on the Contact's live data; false and unknown leave the Enrollment waiting.Omitted, every matching Event arrives.
    condition: Optional[WaitForEventConditionInput] = None
    # The kind property
    kind: Optional[AwaitedEventInput_kind] = None
    # The Event matchers it waits for, at least one, none twice: an Event of a matcher's action whoseproperties pass its filter. A matcher on an action an exit or the goal of the version matcheswith no filter refuses the save, naming the Step: that Event would end the enrollment, nevertake `arrived`.
    matchers: Optional[list[WaitEventMatcherInput]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AwaitedEventInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AwaitedEventInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AwaitedEventInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .awaited_event_input_kind import AwaitedEventInput_kind
        from .wait_event_matcher_input import WaitEventMatcherInput
        from .wait_for_event_condition_input import WaitForEventConditionInput

        from .awaited_event_input_kind import AwaitedEventInput_kind
        from .wait_event_matcher_input import WaitEventMatcherInput
        from .wait_for_event_condition_input import WaitForEventConditionInput

        fields: dict[str, Callable[[Any], None]] = {
            "condition": lambda n : setattr(self, 'condition', n.get_object_value(WaitForEventConditionInput)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AwaitedEventInput_kind)),
            "matchers": lambda n : setattr(self, 'matchers', n.get_collection_of_object_values(WaitEventMatcherInput)),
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
        writer.write_object_value("condition", self.condition)
        writer.write_enum_value("kind", self.kind)
        writer.write_collection_of_object_values("matchers", self.matchers)
    

