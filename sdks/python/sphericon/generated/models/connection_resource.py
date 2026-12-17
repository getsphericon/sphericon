from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .order_subscription_state import OrderSubscriptionState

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
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    id: Optional[str] = None
    # When a verified order most recently conflicted with an accepted financial fact.
    last_order_conflict_at: Optional[datetime.datetime] = None
    # Whether the Instance operator provisioned this Connection.
    managed: Optional[bool] = None
    # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
    name: Optional[str] = None
    # Registration or release may require a retry if the provider call was interrupted.
    order_subscription_state: Optional[OrderSubscriptionState] = None
    # Whether this Connection suspends every attached use.
    paused: Optional[bool] = None
    # The stable Provider identifier.
    provider_id: Optional[str] = None
    # The version of the stored account settings.
    settings_version: Optional[int] = None
    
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
        from .order_subscription_state import OrderSubscriptionState

        from .order_subscription_state import OrderSubscriptionState

        fields: dict[str, Callable[[Any], None]] = {
            "canChangeAuthorization": lambda n : setattr(self, 'can_change_authorization', n.get_bool_value()),
            "canDelete": lambda n : setattr(self, 'can_delete', n.get_bool_value()),
            "canSetPause": lambda n : setattr(self, 'can_set_pause', n.get_bool_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "lastOrderConflictAt": lambda n : setattr(self, 'last_order_conflict_at', n.get_datetime_value()),
            "managed": lambda n : setattr(self, 'managed', n.get_bool_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "orderSubscriptionState": lambda n : setattr(self, 'order_subscription_state', n.get_enum_value(OrderSubscriptionState)),
            "paused": lambda n : setattr(self, 'paused', n.get_bool_value()),
            "providerId": lambda n : setattr(self, 'provider_id', n.get_str_value()),
            "settingsVersion": lambda n : setattr(self, 'settings_version', n.get_int_value()),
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
        writer.write_datetime_value("lastOrderConflictAt", self.last_order_conflict_at)
        writer.write_bool_value("managed", self.managed)
        writer.write_str_value("name", self.name)
        writer.write_enum_value("orderSubscriptionState", self.order_subscription_state)
        writer.write_bool_value("paused", self.paused)
        writer.write_str_value("providerId", self.provider_id)
        writer.write_int_value("settingsVersion", self.settings_version)
        writer.write_additional_data_value(self.additional_data)
    

