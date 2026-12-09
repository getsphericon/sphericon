from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .wait_until_time_of_day_form import WaitUntilTimeOfDay_form
    from .weekday import Weekday

@dataclass
class WaitUntilTimeOfDay(AdditionalDataHolder, BackedModel, Parsable):
    """
    Wait until the next moment a local time comes, on chosen weekdays or on any day, in theContact's time zone, or the Workspace time zone when the Contact has no valid one (ADR 0126)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The form property
    form: Optional[WaitUntilTimeOfDay_form] = None
    # The local time of day
    local_time: Optional[str] = None
    # The weekdays the local time counts on; empty is every day
    weekdays: Optional[list[Weekday]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitUntilTimeOfDay:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitUntilTimeOfDay
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WaitUntilTimeOfDay()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .wait_until_time_of_day_form import WaitUntilTimeOfDay_form
        from .weekday import Weekday

        from .wait_until_time_of_day_form import WaitUntilTimeOfDay_form
        from .weekday import Weekday

        fields: dict[str, Callable[[Any], None]] = {
            "form": lambda n : setattr(self, 'form', n.get_enum_value(WaitUntilTimeOfDay_form)),
            "localTime": lambda n : setattr(self, 'local_time', n.get_str_value()),
            "weekdays": lambda n : setattr(self, 'weekdays', n.get_collection_of_enum_values(Weekday)),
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
        writer.write_enum_value("form", self.form)
        writer.write_str_value("localTime", self.local_time)
        writer.write_collection_of_enum_values("weekdays", self.weekdays)
        writer.write_additional_data_value(self.additional_data)
    

