from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .callback_setup import CallbackSetup
    from .integration_channel import IntegrationChannel
    from .integration_config_kind import IntegrationConfig_kind
    from .sender_values import SenderValues

@dataclass
class IntegrationConfig(AdditionalDataHolder, BackedModel, Parsable):
    """
    Provider config as returned, discriminated by `kind`. Secrets are omitted.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The address the sender is shown by: the value of the use schema's field annotated `x-identity`.
    address: Optional[str] = None
    # How an SMS sender's callbacks reach the Integration's hook; absent for a sender of another Channel.
    callback_setup: Optional[CallbackSetup] = None
    # The Channel the sender sends on.
    channel: Optional[IntegrationChannel] = None
    # The Connection the sender sends through.
    connection_id: Optional[str] = None
    # The kind property
    kind: Optional[IntegrationConfig_kind] = None
    # The Provider's id, as the provider catalog names it.
    provider_id: Optional[str] = None
    # The sender's fields, each a string, as the use schema for the Channel's Capability describes them. A refused value is reported at `config.values.<property>`. A read leaves out the secrets (`writeOnly` in the schema); an edit that leaves one blank keeps the saved one.
    values: Optional[SenderValues] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> IntegrationConfig:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: IntegrationConfig
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return IntegrationConfig()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .callback_setup import CallbackSetup
        from .integration_channel import IntegrationChannel
        from .integration_config_kind import IntegrationConfig_kind
        from .sender_values import SenderValues

        from .callback_setup import CallbackSetup
        from .integration_channel import IntegrationChannel
        from .integration_config_kind import IntegrationConfig_kind
        from .sender_values import SenderValues

        fields: dict[str, Callable[[Any], None]] = {
            "address": lambda n : setattr(self, 'address', n.get_str_value()),
            "callbackSetup": lambda n : setattr(self, 'callback_setup', n.get_enum_value(CallbackSetup)),
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(IntegrationChannel)),
            "connectionId": lambda n : setattr(self, 'connection_id', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(IntegrationConfig_kind)),
            "providerId": lambda n : setattr(self, 'provider_id', n.get_str_value()),
            "values": lambda n : setattr(self, 'values', n.get_object_value(SenderValues)),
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
        writer.write_str_value("address", self.address)
        writer.write_enum_value("callbackSetup", self.callback_setup)
        writer.write_enum_value("channel", self.channel)
        writer.write_str_value("connectionId", self.connection_id)
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("providerId", self.provider_id)
        writer.write_object_value("values", self.values)
        writer.write_additional_data_value(self.additional_data)
    

