from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connection_resource_max_per_day import ConnectionResource_maxPerDay
    from .connection_resource_max_per_second import ConnectionResource_maxPerSecond
    from .connection_standing import ConnectionStanding
    from .provider_limit_status import ProviderLimitStatus

@dataclass
class ConnectionResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    A named authorization to use a Provider account in this Workspace.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Whether Workspace managers may replace its credentials.
    can_change_authorization: Optional[bool] = None
    # Whether Workspace managers may remove it when it has no uses.
    can_delete: Optional[bool] = None
    # Whether Workspace managers may pause or resume it.
    can_set_pause: Optional[bool] = None
    # The Connection ID.
    id: Optional[str] = None
    # Whether the Instance operator provisioned this Connection.
    managed: Optional[bool] = None
    # Provider limit set on the Connection: most messages per rolling 24 hours, shared by every Integration through it; null means none set
    max_per_day: Optional[ConnectionResource_maxPerDay] = None
    # Provider limit set on the Connection: most messages per second, shared by every Integration through it (ADR 0327); null means none set
    max_per_second: Optional[ConnectionResource_maxPerSecond] = None
    # At most 100 characters; surrounding spaces are trimmed, and a name empty then is refused (400)
    name: Optional[str] = None
    # Whether this account needs a look (ADR 0305), as the server decides it from `standing`: it holds its Integrations, or its provider has put it on probation or in its sandbox. What one Integration through it needs is not counted, nor is a quota that could not be read.
    needs_attention: Optional[bool] = None
    # Whether this Connection suspends every attached use.
    paused: Optional[bool] = None
    # The stable Provider identifier.
    provider_id: Optional[str] = None
    # The Provider limit as enforced: the lower of the one set and the quota the provider reports, the one set on a tie
    provider_limit: Optional[ProviderLimitStatus] = None
    # The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. What the provider says of the account does not move it, nor does a token refresh or a store synchronization
    revision: Optional[int] = None
    # The version of the stored account settings.
    settings_version: Optional[int] = None
    # What the provider says about this Connection's account (ADR 0327): read once for every Integration through it, never per Integration.
    standing: Optional[ConnectionStanding] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConnectionResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConnectionResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ConnectionResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connection_resource_max_per_day import ConnectionResource_maxPerDay
        from .connection_resource_max_per_second import ConnectionResource_maxPerSecond
        from .connection_standing import ConnectionStanding
        from .provider_limit_status import ProviderLimitStatus

        from .connection_resource_max_per_day import ConnectionResource_maxPerDay
        from .connection_resource_max_per_second import ConnectionResource_maxPerSecond
        from .connection_standing import ConnectionStanding
        from .provider_limit_status import ProviderLimitStatus

        fields: dict[str, Callable[[Any], None]] = {
            "canChangeAuthorization": lambda n : setattr(self, 'can_change_authorization', n.get_bool_value()),
            "canDelete": lambda n : setattr(self, 'can_delete', n.get_bool_value()),
            "canSetPause": lambda n : setattr(self, 'can_set_pause', n.get_bool_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "managed": lambda n : setattr(self, 'managed', n.get_bool_value()),
            "maxPerDay": lambda n : setattr(self, 'max_per_day', n.get_object_value(ConnectionResource_maxPerDay)),
            "maxPerSecond": lambda n : setattr(self, 'max_per_second', n.get_object_value(ConnectionResource_maxPerSecond)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "needsAttention": lambda n : setattr(self, 'needs_attention', n.get_bool_value()),
            "paused": lambda n : setattr(self, 'paused', n.get_bool_value()),
            "providerId": lambda n : setattr(self, 'provider_id', n.get_str_value()),
            "providerLimit": lambda n : setattr(self, 'provider_limit', n.get_object_value(ProviderLimitStatus)),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "settingsVersion": lambda n : setattr(self, 'settings_version', n.get_int_value()),
            "standing": lambda n : setattr(self, 'standing', n.get_object_value(ConnectionStanding)),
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
        writer.write_bool_value("canChangeAuthorization", self.can_change_authorization)
        writer.write_bool_value("canDelete", self.can_delete)
        writer.write_bool_value("canSetPause", self.can_set_pause)
        writer.write_str_value("id", self.id)
        writer.write_bool_value("managed", self.managed)
        writer.write_object_value("maxPerDay", self.max_per_day)
        writer.write_object_value("maxPerSecond", self.max_per_second)
        writer.write_str_value("name", self.name)
        writer.write_bool_value("needsAttention", self.needs_attention)
        writer.write_bool_value("paused", self.paused)
        writer.write_str_value("providerId", self.provider_id)
        writer.write_object_value("providerLimit", self.provider_limit)
        writer.write_int_value("revision", self.revision)
        writer.write_int_value("settingsVersion", self.settings_version)
        writer.write_object_value("standing", self.standing)
        writer.write_additional_data_value(self.additional_data)
    

