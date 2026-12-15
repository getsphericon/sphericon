from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .create_ses_event_publishing_form_input_form import CreateSesEventPublishingFormInput_form

@dataclass
class CreateSesEventPublishingFormInput(BackedModel, Parsable):
    """
    SES's event-publishing form as a create writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The form property
    form: Optional[CreateSesEventPublishingFormInput_form] = None
    # The HTTP basic auth password the sender posts with. Stored encrypted, never returned. On an update blank keeps the saved one while the adapter and form stay the same, and a new one rotates it: the old one stays accepted until it is retired. A create requires it
    secret: Optional[str] = None
    # The HTTP basic auth user name the sender posts with
    user: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateSesEventPublishingFormInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateSesEventPublishingFormInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CreateSesEventPublishingFormInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .create_ses_event_publishing_form_input_form import CreateSesEventPublishingFormInput_form

        from .create_ses_event_publishing_form_input_form import CreateSesEventPublishingFormInput_form

        fields: dict[str, Callable[[Any], None]] = {
            "form": lambda n : setattr(self, 'form', n.get_enum_value(CreateSesEventPublishingFormInput_form)),
            "secret": lambda n : setattr(self, 'secret', n.get_str_value()),
            "user": lambda n : setattr(self, 'user', n.get_str_value()),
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
        writer.write_str_value("secret", self.secret)
        writer.write_str_value("user", self.user)
    

