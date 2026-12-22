from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connection_check_issue import ConnectionCheckIssue
    from .connection_settings import ConnectionSettings
    from .topic_subscription_state import TopicSubscriptionState

@dataclass
class TopicSubscription(AdditionalDataHolder, BackedModel, Parsable):
    """
    The desired settings and last confirmed state of a topic.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The active property
    active: Optional[bool] = None
    # The canActivate property
    can_activate: Optional[bool] = None
    # The canRemove property
    can_remove: Optional[bool] = None
    # The desiredActive property
    desired_active: Optional[bool] = None
    # The displayName property
    display_name: Optional[str] = None
    # The id property
    id: Optional[str] = None
    # What an account check found standing in the account's way.
    issue: Optional[ConnectionCheckIssue] = None
    # False when the service no longer offers the topic: it cannot be changed, only removed here,and the service may keep the registration it made.
    offered: Optional[bool] = None
    # Write-only account settings. Field names come from the installed Provider manifest.
    parameters: Optional[ConnectionSettings] = None
    # The parametersSchema property
    parameters_schema: Optional[str] = None
    # The state property
    state: Optional[TopicSubscriptionState] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TopicSubscription:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TopicSubscription
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TopicSubscription()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connection_check_issue import ConnectionCheckIssue
        from .connection_settings import ConnectionSettings
        from .topic_subscription_state import TopicSubscriptionState

        from .connection_check_issue import ConnectionCheckIssue
        from .connection_settings import ConnectionSettings
        from .topic_subscription_state import TopicSubscriptionState

        fields: dict[str, Callable[[Any], None]] = {
            "active": lambda n : setattr(self, 'active', n.get_bool_value()),
            "canActivate": lambda n : setattr(self, 'can_activate', n.get_bool_value()),
            "canRemove": lambda n : setattr(self, 'can_remove', n.get_bool_value()),
            "desiredActive": lambda n : setattr(self, 'desired_active', n.get_bool_value()),
            "displayName": lambda n : setattr(self, 'display_name', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "issue": lambda n : setattr(self, 'issue', n.get_enum_value(ConnectionCheckIssue)),
            "offered": lambda n : setattr(self, 'offered', n.get_bool_value()),
            "parameters": lambda n : setattr(self, 'parameters', n.get_object_value(ConnectionSettings)),
            "parametersSchema": lambda n : setattr(self, 'parameters_schema', n.get_str_value()),
            "state": lambda n : setattr(self, 'state', n.get_enum_value(TopicSubscriptionState)),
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
        writer.write_bool_value("active", self.active)
        writer.write_bool_value("canActivate", self.can_activate)
        writer.write_bool_value("canRemove", self.can_remove)
        writer.write_bool_value("desiredActive", self.desired_active)
        writer.write_str_value("displayName", self.display_name)
        writer.write_str_value("id", self.id)
        writer.write_enum_value("issue", self.issue)
        writer.write_bool_value("offered", self.offered)
        writer.write_object_value("parameters", self.parameters)
        writer.write_str_value("parametersSchema", self.parameters_schema)
        writer.write_enum_value("state", self.state)
        writer.write_additional_data_value(self.additional_data)
    

