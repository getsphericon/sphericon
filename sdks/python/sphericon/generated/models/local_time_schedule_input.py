from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .local_time_schedule_input_kind import LocalTimeScheduleInput_kind

@dataclass
class LocalTimeScheduleInput(BackedModel, Parsable):
    """
    The local-time form of a request's schedule (ADR 0157): a date and a time of day reached in each Recipient's time zone. A time that has already come in UTC+14 is a 409 `local_time_passed` naming the earliest date the time of day can still take
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The date the local time is on
    date: Optional[datetime.date] = None
    # The kind property
    kind: Optional[LocalTimeScheduleInput_kind] = None
    # The local time of day, in whole minutes
    time: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> LocalTimeScheduleInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: LocalTimeScheduleInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return LocalTimeScheduleInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .local_time_schedule_input_kind import LocalTimeScheduleInput_kind

        from .local_time_schedule_input_kind import LocalTimeScheduleInput_kind

        fields: dict[str, Callable[[Any], None]] = {
            "date": lambda n : setattr(self, 'date', n.get_date_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(LocalTimeScheduleInput_kind)),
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
        writer.write_date_value("date", self.date)
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("time", self.time)
    

