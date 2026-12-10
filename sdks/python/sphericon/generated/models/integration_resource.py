from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .integration_channel import IntegrationChannel
    from .integration_config import IntegrationConfig
    from .integration_provider import IntegrationProvider
    from .integration_resource_max_per_day import IntegrationResource_maxPerDay
    from .integration_resource_max_per_second import IntegrationResource_maxPerSecond
    from .integration_resource_preset import IntegrationResource_preset
    from .json_object import JsonObject
    from .provider_limit_status import ProviderLimitStatus
    from .timestamp import Timestamp

@dataclass
class IntegrationResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    A sending-provider Integration. Credentials are write-only: the config is returned with secrets redacted.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Delivery channel
    channel: Optional[IntegrationChannel] = None
    # Provider config (secrets redacted)
    config: Optional[IntegrationConfig] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # When the integration was deleted (discarded); null while it is kept. A deleted integration is no longer listed, is read-only and cannot be restored, but stays readable by id for the history that names it; it is never the default, takes no new work, and its hook still reads the provider's callbacks.
    discarded_at: Optional[Timestamp] = None
    # Whether this integration may be used for sending
    enabled: Optional[bool] = None
    # Where the provider posts this Integration's callbacks: paste it into the provider. The key in it is an address, not the authentication (the Preset's signature or secret is)
    hook_url: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # Whether this is the default provider for its channel
    is_default: Optional[bool] = None
    # Provider limit set on the Integration: most messages per rolling 24 hours; null means none
    max_per_day: Optional[IntegrationResource_maxPerDay] = None
    # Provider limit set on the Integration: most messages per second; null means none
    max_per_second: Optional[IntegrationResource_maxPerSecond] = None
    # Human-readable label
    name: Optional[str] = None
    # The Preset's params as saved. A secret param (`writeOnly` in the Preset's schema) is shown as `********`, never its value
    params: Optional[JsonObject] = None
    # The Preset this Integration's provider callbacks are read with; null when it receives none
    preset: Optional[IntegrationResource_preset] = None
    # Concrete provider
    provider: Optional[IntegrationProvider] = None
    # The Provider limit as enforced and 24-hour usage
    provider_limit: Optional[ProviderLimitStatus] = None
    # The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. A provider's reading of the integration (its quota, standing and refusal) does not move it
    revision: Optional[int] = None
    # Names of the secret params that are rotating: a retiring value is still accepted beside the current one
    secrets_retiring: Optional[list[str]] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    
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
        from .integration_channel import IntegrationChannel
        from .integration_config import IntegrationConfig
        from .integration_provider import IntegrationProvider
        from .integration_resource_max_per_day import IntegrationResource_maxPerDay
        from .integration_resource_max_per_second import IntegrationResource_maxPerSecond
        from .integration_resource_preset import IntegrationResource_preset
        from .json_object import JsonObject
        from .provider_limit_status import ProviderLimitStatus
        from .timestamp import Timestamp

        from .integration_channel import IntegrationChannel
        from .integration_config import IntegrationConfig
        from .integration_provider import IntegrationProvider
        from .integration_resource_max_per_day import IntegrationResource_maxPerDay
        from .integration_resource_max_per_second import IntegrationResource_maxPerSecond
        from .integration_resource_preset import IntegrationResource_preset
        from .json_object import JsonObject
        from .provider_limit_status import ProviderLimitStatus
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(IntegrationChannel)),
            "config": lambda n : setattr(self, 'config', n.get_object_value(IntegrationConfig)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "discardedAt": lambda n : setattr(self, 'discarded_at', n.get_object_value(Timestamp)),
            "enabled": lambda n : setattr(self, 'enabled', n.get_bool_value()),
            "hookUrl": lambda n : setattr(self, 'hook_url', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "isDefault": lambda n : setattr(self, 'is_default', n.get_bool_value()),
            "maxPerDay": lambda n : setattr(self, 'max_per_day', n.get_object_value(IntegrationResource_maxPerDay)),
            "maxPerSecond": lambda n : setattr(self, 'max_per_second', n.get_object_value(IntegrationResource_maxPerSecond)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "params": lambda n : setattr(self, 'params', n.get_object_value(JsonObject)),
            "preset": lambda n : setattr(self, 'preset', n.get_object_value(IntegrationResource_preset)),
            "provider": lambda n : setattr(self, 'provider', n.get_enum_value(IntegrationProvider)),
            "providerLimit": lambda n : setattr(self, 'provider_limit', n.get_object_value(ProviderLimitStatus)),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "secretsRetiring": lambda n : setattr(self, 'secrets_retiring', n.get_collection_of_primitive_values(str)),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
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
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("discardedAt", self.discarded_at)
        writer.write_bool_value("enabled", self.enabled)
        writer.write_str_value("hookUrl", self.hook_url)
        writer.write_str_value("id", self.id)
        writer.write_bool_value("isDefault", self.is_default)
        writer.write_object_value("maxPerDay", self.max_per_day)
        writer.write_object_value("maxPerSecond", self.max_per_second)
        writer.write_str_value("name", self.name)
        writer.write_object_value("params", self.params)
        writer.write_object_value("preset", self.preset)
        writer.write_enum_value("provider", self.provider)
        writer.write_object_value("providerLimit", self.provider_limit)
        writer.write_int_value("revision", self.revision)
        writer.write_collection_of_primitive_values("secretsRetiring", self.secrets_retiring)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

