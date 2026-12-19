from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .generic_config_input_kind import GenericConfigInput_kind
    from .integration_channel import IntegrationChannel
    from .sender_values import SenderValues

@dataclass
class GenericConfigInput(BackedModel, Parsable):
    """
    A sender of any Provider: the Channel, the Connection (absent for a Built-in provider such as the Test inbox) and string values checked against the Provider's use schema for the Channel's Capability. A refused value is reported at `config.values.<property>`.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Channel the sender sends on.
    channel: Optional[IntegrationChannel] = None
    # The Connection the sender sends through; omitted for a Built-in provider.
    connection_id: Optional[str] = None
    # The kind property
    kind: Optional[GenericConfigInput_kind] = None
    # The Provider's id, as the provider catalog names it.
    provider_id: Optional[str] = None
    # The sender's fields, each a string, as the use schema for the Channel's Capability describes them.
    values: Optional[SenderValues] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> GenericConfigInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: GenericConfigInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return GenericConfigInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .generic_config_input_kind import GenericConfigInput_kind
        from .integration_channel import IntegrationChannel
        from .sender_values import SenderValues

        from .generic_config_input_kind import GenericConfigInput_kind
        from .integration_channel import IntegrationChannel
        from .sender_values import SenderValues

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(IntegrationChannel)),
            "connectionId": lambda n : setattr(self, 'connection_id', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(GenericConfigInput_kind)),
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
        writer.write_enum_value("channel", self.channel)
        writer.write_str_value("connectionId", self.connection_id)
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("providerId", self.provider_id)
        writer.write_object_value("values", self.values)
    

