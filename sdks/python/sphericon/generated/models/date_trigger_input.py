from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .date_field_input import DateFieldInput
    from .date_recurrence import DateRecurrence
    from .date_trigger_input_kind import DateTriggerInput_kind

@dataclass
class DateTriggerInput(BackedModel, Parsable):
    """
    A Trigger that enrolls a Contact on a date it holds (ADR 0126), as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The date the occurrences come from: the birthday, or a datetime Custom field of theWorkspace's catalogue
    field: Optional[DateFieldInput] = None
    # The kind property
    kind: Optional[DateTriggerInput_kind] = None
    # The time of day of each occurrence, `HH:MM`, in the Contact's time zone
    local_time: Optional[str] = None
    # Days before (negative) or after the date, within 365
    offset_days: Optional[int] = None
    # Every year, or once; the birthday is only yearly
    recurrence: Optional[DateRecurrence] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> DateTriggerInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: DateTriggerInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return DateTriggerInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .date_field_input import DateFieldInput
        from .date_recurrence import DateRecurrence
        from .date_trigger_input_kind import DateTriggerInput_kind

        from .date_field_input import DateFieldInput
        from .date_recurrence import DateRecurrence
        from .date_trigger_input_kind import DateTriggerInput_kind

        fields: dict[str, Callable[[Any], None]] = {
            "field": lambda n : setattr(self, 'field', n.get_object_value(DateFieldInput)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(DateTriggerInput_kind)),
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
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("localTime", self.local_time)
        writer.write_int_value("offsetDays", self.offset_days)
        writer.write_enum_value("recurrence", self.recurrence)
    

