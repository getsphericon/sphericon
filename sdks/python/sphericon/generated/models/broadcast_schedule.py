from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .broadcast_schedule_kind import BroadcastSchedule_kind

@dataclass
class BroadcastSchedule(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Broadcast's schedule, by `kind`: the moment it sends at, or the local time it sends at in each Recipient's time zone (ADR 0157)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The instant the broadcast sends at
    at: Optional[datetime.datetime] = None
    # The date the local time is on
    date: Optional[datetime.date] = None
    # When the send ends: the moment the time comes in UTC−12, the last time zone to reach it. A send held or paced later ends later
    ends_at: Optional[datetime.datetime] = None
    # The kind property
    kind: Optional[BroadcastSchedule_kind] = None
    # When the send starts: the moment the time comes in UTC+14, the first time zone to reach it. The plan runs then
    starts_at: Optional[datetime.datetime] = None
    # The local time of day, in whole minutes
    time: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BroadcastSchedule:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BroadcastSchedule
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BroadcastSchedule()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .broadcast_schedule_kind import BroadcastSchedule_kind

        from .broadcast_schedule_kind import BroadcastSchedule_kind

        fields: dict[str, Callable[[Any], None]] = {
            "at": lambda n : setattr(self, 'at', n.get_datetime_value()),
            "date": lambda n : setattr(self, 'date', n.get_date_value()),
            "endsAt": lambda n : setattr(self, 'ends_at', n.get_datetime_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(BroadcastSchedule_kind)),
            "startsAt": lambda n : setattr(self, 'starts_at', n.get_datetime_value()),
            "time": lambda n : setattr(self, 'time', n.get_str_value()),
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
        writer.write_datetime_value("at", self.at)
        writer.write_date_value("date", self.date)
        writer.write_datetime_value("endsAt", self.ends_at)
        writer.write_enum_value("kind", self.kind)
        writer.write_datetime_value("startsAt", self.starts_at)
        writer.write_str_value("time", self.time)
        writer.write_additional_data_value(self.additional_data)
    

