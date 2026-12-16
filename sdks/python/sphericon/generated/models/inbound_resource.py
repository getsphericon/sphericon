from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .generic_report import GenericReport
    from .inbound_resource_adapter import InboundResource_adapter
    from .postmark_secret import PostmarkSecret
    from .ses_form_resource import SesFormResource

@dataclass
class InboundResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Inbound adapter an Integration reads its callbacks with, as saved
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The adapter property
    adapter: Optional[InboundResource_adapter] = None
    # The form SES's callbacks are read in, as saved
    form: Optional[SesFormResource] = None
    # Whether the SMS over HTTP translator forwards Inbound messages.
    receives_replies: Optional[bool] = None
    # What the sender reports besides bounces, delays and drops
    reports: Optional[list[GenericReport]] = None
    # The secret settings that are rotating: a retiring value is still accepted beside the current one
    secrets_retiring: Optional[list[PostmarkSecret]] = None
    # The secret settings that have a stored value, which no read shows
    secrets_set: Optional[list[PostmarkSecret]] = None
    # The basic auth user name the webhook is verified with
    user: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> InboundResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: InboundResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return InboundResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .generic_report import GenericReport
        from .inbound_resource_adapter import InboundResource_adapter
        from .postmark_secret import PostmarkSecret
        from .ses_form_resource import SesFormResource

        from .generic_report import GenericReport
        from .inbound_resource_adapter import InboundResource_adapter
        from .postmark_secret import PostmarkSecret
        from .ses_form_resource import SesFormResource

        fields: dict[str, Callable[[Any], None]] = {
            "adapter": lambda n : setattr(self, 'adapter', n.get_enum_value(InboundResource_adapter)),
            "form": lambda n : setattr(self, 'form', n.get_object_value(SesFormResource)),
            "receivesReplies": lambda n : setattr(self, 'receives_replies', n.get_bool_value()),
            "reports": lambda n : setattr(self, 'reports', n.get_collection_of_enum_values(GenericReport)),
            "secretsRetiring": lambda n : setattr(self, 'secrets_retiring', n.get_collection_of_enum_values(PostmarkSecret)),
            "secretsSet": lambda n : setattr(self, 'secrets_set', n.get_collection_of_enum_values(PostmarkSecret)),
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
        writer.write_enum_value("adapter", self.adapter)
        writer.write_object_value("form", self.form)
        writer.write_bool_value("receivesReplies", self.receives_replies)
        writer.write_collection_of_enum_values("reports", self.reports)
        writer.write_collection_of_enum_values("secretsRetiring", self.secrets_retiring)
        writer.write_collection_of_enum_values("secretsSet", self.secrets_set)
        writer.write_str_value("user", self.user)
        writer.write_additional_data_value(self.additional_data)
    

