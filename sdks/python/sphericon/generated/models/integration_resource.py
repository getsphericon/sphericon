from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .hold_reason import HoldReason
    from .inbound_resource import InboundResource
    from .integration_channel import IntegrationChannel
    from .integration_config import IntegrationConfig
    from .sender_warning import SenderWarning
    from .timestamp import Timestamp

@dataclass
class IntegrationResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Sending integration. Provider authorization for a connected sender is managed on its Connection.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Delivery channel
    channel: Optional[IntegrationChannel] = None
    # Provider config (secrets redacted)
    config: Optional[IntegrationConfig] = None
    # Why the Connection this sender sends through holds it (ADR 0327): `provider_stopped` or `provider_refused`, the Connection's standing, which holds every sender through it; or `no_connection` for a sender of a Provider that is not a Built-in provider and has no Connection (ADR 0327); null when nothing holds it.
    connection_hold: Optional[HoldReason] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # When the integration was deleted (discarded); null while it is kept. A deleted integration is no longer listed, is read-only and cannot be restored, but stays readable by id for the history that names it; it is never the default, takes no new work, and its hook still reads the provider's callbacks.
    discarded_at: Optional[Timestamp] = None
    # Whether this integration may be used for sending
    enabled: Optional[bool] = None
    # Where the provider posts this Integration's callbacks: paste it into the provider. The key in it is an address, not the authentication (the adapter's signature or secret is)
    hook_url: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # The Inbound adapter this Integration's provider callbacks are read with, with its settings (secrets are never returned); null when it names none
    inbound: Optional[InboundResource] = None
    # The names of the Inbound adapters this Integration's provider lets a caller choose among, as its Provider's manifest lists them: empty where its adapter is fixed by the Provider or it takes none (the Test inbox)
    inbound_adapters: Optional[list[str]] = None
    # Whether this is the default provider for its channel
    is_default: Optional[bool] = None
    # Human-readable label
    name: Optional[str] = None
    # Concrete provider
    provider: Optional[str] = None
    # The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. A provider's reading of the integration (its quota, standing and refusal) does not move it
    revision: Optional[int] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    # What is wrong with this sender's settings, by code and property; the caller words it. Empty when nothing is.
    warnings: Optional[list[SenderWarning]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> IntegrationResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: IntegrationResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return IntegrationResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .hold_reason import HoldReason
        from .inbound_resource import InboundResource
        from .integration_channel import IntegrationChannel
        from .integration_config import IntegrationConfig
        from .sender_warning import SenderWarning
        from .timestamp import Timestamp

        from .hold_reason import HoldReason
        from .inbound_resource import InboundResource
        from .integration_channel import IntegrationChannel
        from .integration_config import IntegrationConfig
        from .sender_warning import SenderWarning
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(IntegrationChannel)),
            "config": lambda n : setattr(self, 'config', n.get_object_value(IntegrationConfig)),
            "connectionHold": lambda n : setattr(self, 'connection_hold', n.get_enum_value(HoldReason)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "discardedAt": lambda n : setattr(self, 'discarded_at', n.get_object_value(Timestamp)),
            "enabled": lambda n : setattr(self, 'enabled', n.get_bool_value()),
            "hookUrl": lambda n : setattr(self, 'hook_url', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "inbound": lambda n : setattr(self, 'inbound', n.get_object_value(InboundResource)),
            "inboundAdapters": lambda n : setattr(self, 'inbound_adapters', n.get_collection_of_primitive_values(str)),
            "isDefault": lambda n : setattr(self, 'is_default', n.get_bool_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "provider": lambda n : setattr(self, 'provider', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
            "warnings": lambda n : setattr(self, 'warnings', n.get_collection_of_object_values(SenderWarning)),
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
        writer.write_object_value("config", self.config)
        writer.write_enum_value("connectionHold", self.connection_hold)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("discardedAt", self.discarded_at)
        writer.write_bool_value("enabled", self.enabled)
        writer.write_str_value("hookUrl", self.hook_url)
        writer.write_str_value("id", self.id)
        writer.write_object_value("inbound", self.inbound)
        writer.write_collection_of_primitive_values("inboundAdapters", self.inbound_adapters)
        writer.write_bool_value("isDefault", self.is_default)
        writer.write_str_value("name", self.name)
        writer.write_str_value("provider", self.provider)
        writer.write_int_value("revision", self.revision)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_collection_of_object_values("warnings", self.warnings)
        writer.write_additional_data_value(self.additional_data)
    

