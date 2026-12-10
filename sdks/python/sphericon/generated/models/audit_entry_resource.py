from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .audit_action import AuditAction
    from .audit_actor import AuditActor
    from .audit_credential import AuditCredential
    from .audit_entry_resource_ip import AuditEntryResource_ip
    from .audit_entry_resource_request_id import AuditEntryResource_requestId
    from .audit_entry_resource_user_agent import AuditEntryResource_userAgent
    from .audit_target import AuditTarget
    from .json_object import JsonObject

@dataclass
class AuditEntryResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    One immutable Audit entry (Enterprise)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # What was done
    action: Optional[AuditAction] = None
    # Who did it
    actor: Optional[AuditActor] = None
    # What the actor acted with; null for the system, a staff member and work the server does for a User
    credential: Optional[AuditCredential] = None
    # Before/after of the changed fields; secrets appear as changed only
    diff: Optional[JsonObject] = None
    # Unique identifier
    id: Optional[str] = None
    # Client address of the change
    ip: Optional[AuditEntryResource_ip] = None
    # When the change happened
    occurred_at: Optional[datetime.datetime] = None
    # Request id of the change
    request_id: Optional[AuditEntryResource_requestId] = None
    # What it was done to
    target: Optional[AuditTarget] = None
    # Client user agent of the change
    user_agent: Optional[AuditEntryResource_userAgent] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AuditEntryResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AuditEntryResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AuditEntryResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .audit_action import AuditAction
        from .audit_actor import AuditActor
        from .audit_credential import AuditCredential
        from .audit_entry_resource_ip import AuditEntryResource_ip
        from .audit_entry_resource_request_id import AuditEntryResource_requestId
        from .audit_entry_resource_user_agent import AuditEntryResource_userAgent
        from .audit_target import AuditTarget
        from .json_object import JsonObject

        from .audit_action import AuditAction
        from .audit_actor import AuditActor
        from .audit_credential import AuditCredential
        from .audit_entry_resource_ip import AuditEntryResource_ip
        from .audit_entry_resource_request_id import AuditEntryResource_requestId
        from .audit_entry_resource_user_agent import AuditEntryResource_userAgent
        from .audit_target import AuditTarget
        from .json_object import JsonObject

        fields: dict[str, Callable[[Any], None]] = {
            "action": lambda n : setattr(self, 'action', n.get_enum_value(AuditAction)),
            "actor": lambda n : setattr(self, 'actor', n.get_object_value(AuditActor)),
            "credential": lambda n : setattr(self, 'credential', n.get_object_value(AuditCredential)),
            "diff": lambda n : setattr(self, 'diff', n.get_object_value(JsonObject)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "ip": lambda n : setattr(self, 'ip', n.get_object_value(AuditEntryResource_ip)),
            "occurredAt": lambda n : setattr(self, 'occurred_at', n.get_datetime_value()),
            "requestId": lambda n : setattr(self, 'request_id', n.get_object_value(AuditEntryResource_requestId)),
            "target": lambda n : setattr(self, 'target', n.get_object_value(AuditTarget)),
            "userAgent": lambda n : setattr(self, 'user_agent', n.get_object_value(AuditEntryResource_userAgent)),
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
        writer.write_enum_value("action", self.action)
        writer.write_object_value("actor", self.actor)
        writer.write_object_value("credential", self.credential)
        writer.write_object_value("diff", self.diff)
        writer.write_str_value("id", self.id)
        writer.write_object_value("ip", self.ip)
        writer.write_datetime_value("occurredAt", self.occurred_at)
        writer.write_object_value("requestId", self.request_id)
        writer.write_object_value("target", self.target)
        writer.write_object_value("userAgent", self.user_agent)
        writer.write_additional_data_value(self.additional_data)
    

