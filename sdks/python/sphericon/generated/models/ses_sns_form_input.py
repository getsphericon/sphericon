from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .ses_sns_form_input_form import SesSnsFormInput_form

@dataclass
class SesSnsFormInput(BackedModel, Parsable):
    """
    SES's SNS form (`sns`): signed notifications of the one topic your SES events are published to. A signed notification from any other topic is refused
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The form property
    form: Optional[SesSnsFormInput_form] = None
    # The SNS topic your SES events are published to
    topic: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SesSnsFormInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SesSnsFormInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SesSnsFormInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .ses_sns_form_input_form import SesSnsFormInput_form

        from .ses_sns_form_input_form import SesSnsFormInput_form

        fields: dict[str, Callable[[Any], None]] = {
            "form": lambda n : setattr(self, 'form', n.get_enum_value(SesSnsFormInput_form)),
            "topic": lambda n : setattr(self, 'topic', n.get_str_value()),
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
        writer.write_enum_value("form", self.form)
        writer.write_str_value("topic", self.topic)
    

