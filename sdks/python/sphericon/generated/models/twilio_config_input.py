from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .twilio_config_input_api_key_sid import TwilioConfigInput_apiKeySid
    from .twilio_config_input_kind import TwilioConfigInput_kind

@dataclass
class TwilioConfigInput(BackedModel, Parsable):
    """
    A Workspace's own Twilio account on the `sms` channel. Saving it reads the sender with the credentials (a wrong or revoked key is a 422) and points the sender's inbound messages, and a Messaging Service's delivery reports, at the integration's hook. The Auth Token that signs Twilio's callbacks is the `twilio` Preset's `auth_token` param, kept and rotated apart from these credentials
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Account SID (`AC…`)
    account_sid: Optional[str] = None
    # An API key's SID (`SK…`) to send with; omit or null to send with the Account SID and its Auth Token
    api_key_sid: Optional[TwilioConfigInput_apiKeySid] = None
    # What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG…`)
    from_: Optional[str] = None
    # The kind property
    kind: Optional[TwilioConfigInput_kind] = None
    # The API key's secret, or the Auth Token when no API key is given. Write-only: blank on an update keeps the stored one while the Account SID and the API key stay the same
    secret: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TwilioConfigInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TwilioConfigInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TwilioConfigInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .twilio_config_input_api_key_sid import TwilioConfigInput_apiKeySid
        from .twilio_config_input_kind import TwilioConfigInput_kind

        from .twilio_config_input_api_key_sid import TwilioConfigInput_apiKeySid
        from .twilio_config_input_kind import TwilioConfigInput_kind

        fields: dict[str, Callable[[Any], None]] = {
            "accountSid": lambda n : setattr(self, 'account_sid', n.get_str_value()),
            "apiKeySid": lambda n : setattr(self, 'api_key_sid', n.get_object_value(TwilioConfigInput_apiKeySid)),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(TwilioConfigInput_kind)),
            "secret": lambda n : setattr(self, 'secret', n.get_str_value()),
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
        writer.write_str_value("accountSid", self.account_sid)
        writer.write_object_value("apiKeySid", self.api_key_sid)
        writer.write_str_value("from", self.from_)
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("secret", self.secret)
    

