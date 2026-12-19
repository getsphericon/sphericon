from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .callback_setup import CallbackSetup
    from .connected_sms_config_kind import ConnectedSmsConfig_kind
    from .sms_sender_settings import SmsSenderSettings

@dataclass
class ConnectedSmsConfig(AdditionalDataHolder, BackedModel, Parsable):
    """
    The settings and callback setup outcome for a Connection-backed SMS sender.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # How an SMS sender's callbacks reach the Integration's hook (ADR 0308).
    callback_setup: Optional[CallbackSetup] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    connection_id: Optional[str] = None
    # The kind property
    kind: Optional[ConnectedSmsConfig_kind] = None
    # An SMS sender's settings: the object the Provider's SMS use schema describes (`from` and the fields it depends on).
    settings: Optional[SmsSenderSettings] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConnectedSmsConfig:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConnectedSmsConfig
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ConnectedSmsConfig()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .callback_setup import CallbackSetup
        from .connected_sms_config_kind import ConnectedSmsConfig_kind
        from .sms_sender_settings import SmsSenderSettings

        from .callback_setup import CallbackSetup
        from .connected_sms_config_kind import ConnectedSmsConfig_kind
        from .sms_sender_settings import SmsSenderSettings

        fields: dict[str, Callable[[Any], None]] = {
            "callbackSetup": lambda n : setattr(self, 'callback_setup', n.get_enum_value(CallbackSetup)),
            "connectionId": lambda n : setattr(self, 'connection_id', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(ConnectedSmsConfig_kind)),
            "settings": lambda n : setattr(self, 'settings', n.get_object_value(SmsSenderSettings)),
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
        writer.write_enum_value("callbackSetup", self.callback_setup)
        writer.write_str_value("connectionId", self.connection_id)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("settings", self.settings)
        writer.write_additional_data_value(self.additional_data)
    

