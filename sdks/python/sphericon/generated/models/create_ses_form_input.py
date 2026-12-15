from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .create_ses_event_publishing_form_input import CreateSesEventPublishingFormInput
    from .ses_sns_form_input import SesSnsFormInput

@dataclass
class CreateSesFormInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes CreateSesEventPublishingFormInput, SesSnsFormInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type CreateSesEventPublishingFormInput
    create_ses_event_publishing_form_input: Optional[CreateSesEventPublishingFormInput] = None
    # Composed type representation for type SesSnsFormInput
    ses_sns_form_input: Optional[SesSnsFormInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateSesFormInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateSesFormInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("form")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = CreateSesFormInput()
        if mapping_value and mapping_value.casefold() == "eventPublishing".casefold():
            from .create_ses_event_publishing_form_input import CreateSesEventPublishingFormInput

            result.create_ses_event_publishing_form_input = CreateSesEventPublishingFormInput()
        elif mapping_value and mapping_value.casefold() == "sns".casefold():
            from .ses_sns_form_input import SesSnsFormInput

            result.ses_sns_form_input = SesSnsFormInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .create_ses_event_publishing_form_input import CreateSesEventPublishingFormInput
        from .ses_sns_form_input import SesSnsFormInput

        if self.create_ses_event_publishing_form_input:
            return self.create_ses_event_publishing_form_input.get_field_deserializers()
        if self.ses_sns_form_input:
            return self.ses_sns_form_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.create_ses_event_publishing_form_input is not None:
            writer.write_object_value(None, self.create_ses_event_publishing_form_input)
        elif self.ses_sns_form_input is not None:
            writer.write_object_value(None, self.ses_sns_form_input)
    

