from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .ses_event_publishing_form_resource_form import SesEventPublishingFormResource_form
    from .ses_event_publishing_secret import SesEventPublishingSecret

@dataclass
class SesEventPublishingFormResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    SES's event-publishing form as saved
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The form property
    form: Optional[SesEventPublishingFormResource_form] = None
    # The secret settings that are rotating: a retiring value is still accepted beside the current one
    secrets_retiring: Optional[list[SesEventPublishingSecret]] = None
    # The secret settings that have a stored value, which no read shows
    secrets_set: Optional[list[SesEventPublishingSecret]] = None
    # The HTTP basic auth user name
    user: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SesEventPublishingFormResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SesEventPublishingFormResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SesEventPublishingFormResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .ses_event_publishing_form_resource_form import SesEventPublishingFormResource_form
        from .ses_event_publishing_secret import SesEventPublishingSecret

        from .ses_event_publishing_form_resource_form import SesEventPublishingFormResource_form
        from .ses_event_publishing_secret import SesEventPublishingSecret

        fields: dict[str, Callable[[Any], None]] = {
            "form": lambda n : setattr(self, 'form', n.get_enum_value(SesEventPublishingFormResource_form)),
            "secretsRetiring": lambda n : setattr(self, 'secrets_retiring', n.get_collection_of_enum_values(SesEventPublishingSecret)),
            "secretsSet": lambda n : setattr(self, 'secrets_set', n.get_collection_of_enum_values(SesEventPublishingSecret)),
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
        writer.write_collection_of_enum_values("secretsRetiring", self.secrets_retiring)
        writer.write_collection_of_enum_values("secretsSet", self.secrets_set)
        writer.write_str_value("user", self.user)
        writer.write_additional_data_value(self.additional_data)
    

