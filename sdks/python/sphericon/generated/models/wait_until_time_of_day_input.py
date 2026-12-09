from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .wait_until_time_of_day_input_form import WaitUntilTimeOfDayInput_form
    from .weekday import Weekday

@dataclass
class WaitUntilTimeOfDayInput(BackedModel, Parsable):
    """
    Wait until the next moment a local time comes, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The form property
    form: Optional[WaitUntilTimeOfDayInput_form] = None
    # The local time of day
    local_time: Optional[str] = None
    # The weekdays the local time counts on, each at most once; omitted or empty is every day
    weekdays: Optional[list[Weekday]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitUntilTimeOfDayInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitUntilTimeOfDayInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WaitUntilTimeOfDayInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .wait_until_time_of_day_input_form import WaitUntilTimeOfDayInput_form
        from .weekday import Weekday

        from .wait_until_time_of_day_input_form import WaitUntilTimeOfDayInput_form
        from .weekday import Weekday

        fields: dict[str, Callable[[Any], None]] = {
            "form": lambda n : setattr(self, 'form', n.get_enum_value(WaitUntilTimeOfDayInput_form)),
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
    

