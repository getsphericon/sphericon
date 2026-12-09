from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .date_field import DateField
    from .date_recurrence import DateRecurrence
    from .date_trigger_kind import DateTrigger_kind

@dataclass
class DateTrigger(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Trigger that enrolls a Contact on a date it holds (ADR 0126): on each anniversary of itsbirthday or of a datetime Custom field, or once on such a field, `offsetDays` before or after it,at `localTime` in the Contact's time zone, or in the Workspace time zone when the Contact has novalid one. A yearly date enrolls a Contact at most once per anniversary year, the year of the datethe offset counts from, and a once date at most once ever; an occurrence while the previousenrollment is still active is skipped. Only occurrences after the automation was publishedenroll, at most 24 hours late, and the enrollment begins at the occurrence's moment with notriggering Event. A date Trigger has no entry policy, cooldown or Enrollment key, and no rule'senroll action may name its automation.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The date the occurrences come from
    field: Optional[DateField] = None
    # The kind property
    kind: Optional[DateTrigger_kind] = None
    # The time of day of each occurrence, in the Contact's time zone
    local_time: Optional[str] = None
    # Days before (negative) or after the date
    offset_days: Optional[int] = None
    # Every year, or once
    recurrence: Optional[DateRecurrence] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> DateTrigger:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: DateTrigger
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return DateTrigger()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .date_field import DateField
        from .date_recurrence import DateRecurrence
        from .date_trigger_kind import DateTrigger_kind

        from .date_field import DateField
        from .date_recurrence import DateRecurrence
        from .date_trigger_kind import DateTrigger_kind

        fields: dict[str, Callable[[Any], None]] = {
            "field": lambda n : setattr(self, 'field', n.get_object_value(DateField)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(DateTrigger_kind)),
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
        writer.write_additional_data_value(self.additional_data)
    

