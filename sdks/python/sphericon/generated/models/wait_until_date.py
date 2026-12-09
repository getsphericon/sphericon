from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .date_field import DateField
    from .date_recurrence import DateRecurrence
    from .wait_until_date_form import WaitUntilDate_form

@dataclass
class WaitUntilDate(AdditionalDataHolder, BackedModel, Parsable):
    """
    Wait until the next occurrence of a date the Contact holds (ADR 0126), at or after the momentthe Enrollment reaches the Step: `offsetDays` before or after the date, at `localTime` in theContact's time zone, or the Workspace time zone when the Contact has no valid one. A yearly datewaits for its next anniversary, from the year after the date's own; a once date for the dateitself. When there is no such moment within 366 days the Enrollment goes on at once, and thereport counts why: the moment has passed (`past`), the Contact holds no date in the field(`no_date`), or it lies more than 366 days ahead (`beyond_bound`).
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The date the occurrences come from
    field: Optional[DateField] = None
    # The form property
    form: Optional[WaitUntilDate_form] = None
    # The time of day of each occurrence, in the Contact's time zone
    local_time: Optional[str] = None
    # Days before (negative) or after the date
    offset_days: Optional[int] = None
    # Every year, or once
    recurrence: Optional[DateRecurrence] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitUntilDate:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitUntilDate
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WaitUntilDate()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .date_field import DateField
        from .date_recurrence import DateRecurrence
        from .wait_until_date_form import WaitUntilDate_form

        from .date_field import DateField
        from .date_recurrence import DateRecurrence
        from .wait_until_date_form import WaitUntilDate_form

        fields: dict[str, Callable[[Any], None]] = {
            "field": lambda n : setattr(self, 'field', n.get_object_value(DateField)),
            "form": lambda n : setattr(self, 'form', n.get_enum_value(WaitUntilDate_form)),
            "localTime": lambda n : setattr(self, 'local_time', n.get_str_value()),
            "offsetDays": lambda n : setattr(self, 'offset_days', n.get_int_value()),
            "recurrence": lambda n : setattr(self, 'recurrence', n.get_enum_value(DateRecurrence)),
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
        writer.write_object_value("field", self.field)
        writer.write_enum_value("form", self.form)
        writer.write_str_value("localTime", self.local_time)
        writer.write_int_value("offsetDays", self.offset_days)
        writer.write_enum_value("recurrence", self.recurrence)
        writer.write_additional_data_value(self.additional_data)
    

