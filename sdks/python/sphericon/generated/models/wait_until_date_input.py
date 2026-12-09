from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .date_field_input import DateFieldInput
    from .date_recurrence import DateRecurrence
    from .wait_until_date_input_form import WaitUntilDateInput_form

@dataclass
class WaitUntilDateInput(BackedModel, Parsable):
    """
    Wait until the next occurrence of a date the Contact holds, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The date the occurrences come from: the birthday, or a datetime Custom field of theWorkspace's catalogue
    field: Optional[DateFieldInput] = None
    # The form property
    form: Optional[WaitUntilDateInput_form] = None
    # The time of day of each occurrence, `HH:MM`, in the Contact's time zone
    local_time: Optional[str] = None
    # Days before (negative) or after the date, within 365
    offset_days: Optional[int] = None
    # Every year, or once; the birthday is only yearly
    recurrence: Optional[DateRecurrence] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitUntilDateInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitUntilDateInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WaitUntilDateInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .date_field_input import DateFieldInput
        from .date_recurrence import DateRecurrence
        from .wait_until_date_input_form import WaitUntilDateInput_form

        from .date_field_input import DateFieldInput
        from .date_recurrence import DateRecurrence
        from .wait_until_date_input_form import WaitUntilDateInput_form

        fields: dict[str, Callable[[Any], None]] = {
            "field": lambda n : setattr(self, 'field', n.get_object_value(DateFieldInput)),
            "form": lambda n : setattr(self, 'form', n.get_enum_value(WaitUntilDateInput_form)),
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
    

