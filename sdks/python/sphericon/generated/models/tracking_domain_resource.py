from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .cname_record import CnameRecord
    from .dns_record import DnsRecord
    from .timestamp import Timestamp
    from .tracking_domain_rotation_state import TrackingDomainRotationState
    from .tracking_domain_serving_state import TrackingDomainServingState
    from .tracking_reason import TrackingReason

@dataclass
class TrackingDomainResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Tracking domain of the Workspace (ADR 0071): a host of its own on which the links of its mail and the first-party tracker are served
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # The host, lower case with IDN as punycode, e.g. "t.example.com"
    host: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # When the host was most recently checked (null = never)
    last_checked_at: Optional[Timestamp] = None
    # The TXT record to publish beside the CNAME, which shows the host is this Workspace's: everycheck needs both (ADR 0173)
    ownership_record: Optional[DnsRecord] = None
    # Why the host is not advancing; absent when nothing holds it back
    reason: Optional[TrackingReason] = None
    # The CNAME to publish
    record: Optional[CnameRecord] = None
    # What the host does for the Workspace
    rotation_state: Optional[TrackingDomainRotationState] = None
    # When the host first served (null = never): only a host that served is retired rather than deleted
    served_at: Optional[Timestamp] = None
    # Where the host is on its way to serving
    serving_state: Optional[TrackingDomainServingState] = None
    # When the serving state most recently changed (null = never)
    serving_state_changed_at: Optional[Timestamp] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TrackingDomainResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TrackingDomainResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TrackingDomainResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .cname_record import CnameRecord
        from .dns_record import DnsRecord
        from .timestamp import Timestamp
        from .tracking_domain_rotation_state import TrackingDomainRotationState
        from .tracking_domain_serving_state import TrackingDomainServingState
        from .tracking_reason import TrackingReason

        from .cname_record import CnameRecord
        from .dns_record import DnsRecord
        from .timestamp import Timestamp
        from .tracking_domain_rotation_state import TrackingDomainRotationState
        from .tracking_domain_serving_state import TrackingDomainServingState
        from .tracking_reason import TrackingReason

        fields: dict[str, Callable[[Any], None]] = {
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "host": lambda n : setattr(self, 'host', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "lastCheckedAt": lambda n : setattr(self, 'last_checked_at', n.get_object_value(Timestamp)),
            "ownershipRecord": lambda n : setattr(self, 'ownership_record', n.get_object_value(DnsRecord)),
            "reason": lambda n : setattr(self, 'reason', n.get_enum_value(TrackingReason)),
            "record": lambda n : setattr(self, 'record', n.get_object_value(CnameRecord)),
            "rotationState": lambda n : setattr(self, 'rotation_state', n.get_enum_value(TrackingDomainRotationState)),
            "servedAt": lambda n : setattr(self, 'served_at', n.get_object_value(Timestamp)),
            "servingState": lambda n : setattr(self, 'serving_state', n.get_enum_value(TrackingDomainServingState)),
            "servingStateChangedAt": lambda n : setattr(self, 'serving_state_changed_at', n.get_object_value(Timestamp)),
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
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("host", self.host)
        writer.write_str_value("id", self.id)
        writer.write_object_value("lastCheckedAt", self.last_checked_at)
        writer.write_object_value("ownershipRecord", self.ownership_record)
        writer.write_enum_value("reason", self.reason)
        writer.write_object_value("record", self.record)
        writer.write_enum_value("rotationState", self.rotation_state)
        writer.write_object_value("servedAt", self.served_at)
        writer.write_enum_value("servingState", self.serving_state)
        writer.write_object_value("servingStateChangedAt", self.serving_state_changed_at)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

