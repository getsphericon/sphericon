from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_matcher_input import EventMatcherInput

from .event_matcher_input import EventMatcherInput

@dataclass
class CreateAutomationInput_goalEvent(EventMatcherInput, AdditionalDataHolder, Parsable):
    """
    The Event matcher that ends an active enrollment as goal_reached; it may share an action withthe trigger and the exits. Null or omitted is none.
    """
    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateAutomationInput_goalEvent:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateAutomationInput_goalEvent
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CreateAutomationInput_goalEvent()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_matcher_input import EventMatcherInput

        from .event_matcher_input import EventMatcherInput

        fields: dict[str, Callable[[Any], None]] = {
        }
        super_fields = super().get_field_deserializers()
        fields.update(super_fields)
        return fields
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        super().serialize(writer)
        writer.write_additional_data_value(self.additional_data)
    

