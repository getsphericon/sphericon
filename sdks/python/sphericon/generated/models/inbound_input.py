from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .generic_report import GenericReport
    from .inbound_input_adapter import InboundInput_adapter
    from .ses_form_input import SesFormInput

@dataclass
class InboundInput(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Inbound adapter an Integration reads its provider's callbacks with, and its settings, as an update writes it, discriminated by `adapter`. Changing the adapter requires its settings in full: no secret carries over. An Amazon SES integration may take `ses`; an SMTP integration may also take `postmark`, `mailgun` or `generic`; an SMS over HTTP integration may take `generic`; a Telegram integration always reads with `telegram`, and a Twilio integration with `twilio`, which no other integration takes
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The adapter property
    adapter: Optional[InboundInput_adapter] = None
    # The Auth Token of the Twilio account, which signs every callback even when messages are sent with an API key. Rotates as `secret` of SES's event-publishing form does. A Twilio account that sends with its Auth Token has its callbacks signed with that token when a create leaves the adapter out
    auth_token: Optional[str] = None
    # The form SES's callbacks are read in, with its settings, as an update writes it. Changing the form requires the new form's settings in full: no secret carries over
    form: Optional[SesFormInput] = None
    # Whether the SMS over HTTP translator forwards Inbound messages, independently of its Delivery notices. Defaults to false when omitted.
    receives_replies: Optional[bool] = None
    # The kinds of notice, besides bounces, delays and drops, that this sender reports: a kind left out is stored but counts in no rate and no run of soft bounces. May be empty
    reports: Optional[list[GenericReport]] = None
    # The basic auth password set in the webhook URL. Rotates as `secret` of SES's event-publishing form does
    secret: Optional[str] = None
    # The account-wide HTTP webhook signing key (Mailgun's Settings, API Security; not an API key). Rotates as `secret` of SES's event-publishing form does
    signing_key: Optional[str] = None
    # The basic auth user name set in the webhook URL
    user: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> InboundInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: InboundInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return InboundInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .generic_report import GenericReport
        from .inbound_input_adapter import InboundInput_adapter
        from .ses_form_input import SesFormInput

        from .generic_report import GenericReport
        from .inbound_input_adapter import InboundInput_adapter
        from .ses_form_input import SesFormInput

        fields: dict[str, Callable[[Any], None]] = {
            "adapter": lambda n : setattr(self, 'adapter', n.get_enum_value(InboundInput_adapter)),
            "authToken": lambda n : setattr(self, 'auth_token', n.get_str_value()),
            "form": lambda n : setattr(self, 'form', n.get_object_value(SesFormInput)),
            "receivesReplies": lambda n : setattr(self, 'receives_replies', n.get_bool_value()),
            "reports": lambda n : setattr(self, 'reports', n.get_collection_of_enum_values(GenericReport)),
            "secret": lambda n : setattr(self, 'secret', n.get_str_value()),
            "signingKey": lambda n : setattr(self, 'signing_key', n.get_str_value()),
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
        writer.write_str_value("authToken", self.auth_token)
        writer.write_object_value("form", self.form)
        writer.write_bool_value("receivesReplies", self.receives_replies)
        writer.write_collection_of_enum_values("reports", self.reports)
        writer.write_str_value("secret", self.secret)
        writer.write_str_value("signingKey", self.signing_key)
        writer.write_str_value("user", self.user)
        writer.write_additional_data_value(self.additional_data)
    

