from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .engagement_tracking_state_test_input import EngagementTrackingStateTestInput
    from .presence_test_input import PresenceTestInput

@dataclass
class EngagementTrackingTestInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes EngagementTrackingStateTestInput, PresenceTestInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type EngagementTrackingStateTestInput
    engagement_tracking_state_test_input: Optional[EngagementTrackingStateTestInput] = None
    # Composed type representation for type PresenceTestInput
    presence_test_input: Optional[PresenceTestInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EngagementTrackingTestInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EngagementTrackingTestInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = EngagementTrackingTestInput()
        if mapping_value and mapping_value.casefold() == "text".casefold():
            from .engagement_tracking_state_test_input import EngagementTrackingStateTestInput

            result.engagement_tracking_state_test_input = EngagementTrackingStateTestInput()
        elif mapping_value and mapping_value.casefold() == "presence".casefold():
            from .presence_test_input import PresenceTestInput

            result.presence_test_input = PresenceTestInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .engagement_tracking_state_test_input import EngagementTrackingStateTestInput
        from .presence_test_input import PresenceTestInput

        if self.engagement_tracking_state_test_input:
            return self.engagement_tracking_state_test_input.get_field_deserializers()
        if self.presence_test_input:
            return self.presence_test_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.engagement_tracking_state_test_input is not None:
            writer.write_object_value(None, self.engagement_tracking_state_test_input)
        elif self.presence_test_input is not None:
            writer.write_object_value(None, self.presence_test_input)
    

