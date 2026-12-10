from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .sms_from_kind import SmsFromKind
    from .twilio_config_api_key_sid import TwilioConfig_apiKeySid
    from .twilio_config_kind import TwilioConfig_kind

@dataclass
class TwilioConfig(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Twilio account without its secret
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Account SID
    account_sid: Optional[str] = None
    # The API key messages are sent with; null when they are sent with the Auth Token
    api_key_sid: Optional[TwilioConfig_apiKeySid] = None
    # Whether connecting pointed the sender's callbacks at the hook. False for an alphanumeric sender ID, which receives nothing, and when the credentials may not change the sender: then paste `hookUrl` into Twilio as the sender's inbound and status callback
    callbacks_set: Optional[bool] = None
    # What messages go out from
    from_: Optional[str] = None
    # What kind of sender `from` is
    from_kind: Optional[SmsFromKind] = None
    # The kind property
    kind: Optional[TwilioConfig_kind] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TwilioConfig:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TwilioConfig
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TwilioConfig()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .sms_from_kind import SmsFromKind
        from .twilio_config_api_key_sid import TwilioConfig_apiKeySid
        from .twilio_config_kind import TwilioConfig_kind

        from .sms_from_kind import SmsFromKind
        from .twilio_config_api_key_sid import TwilioConfig_apiKeySid
        from .twilio_config_kind import TwilioConfig_kind

        fields: dict[str, Callable[[Any], None]] = {
            "accountSid": lambda n : setattr(self, 'account_sid', n.get_str_value()),
            "apiKeySid": lambda n : setattr(self, 'api_key_sid', n.get_object_value(TwilioConfig_apiKeySid)),
            "callbacksSet": lambda n : setattr(self, 'callbacks_set', n.get_bool_value()),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "fromKind": lambda n : setattr(self, 'from_kind', n.get_enum_value(SmsFromKind)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(TwilioConfig_kind)),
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
        writer.write_bool_value("callbacksSet", self.callbacks_set)
        writer.write_str_value("from", self.from_)
        writer.write_enum_value("fromKind", self.from_kind)
        writer.write_enum_value("kind", self.kind)
        writer.write_additional_data_value(self.additional_data)
    

