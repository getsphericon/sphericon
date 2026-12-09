from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .yearly_enrollment_occurrence_recurrence import YearlyEnrollmentOccurrence_recurrence

@dataclass
class YearlyEnrollmentOccurrence(AdditionalDataHolder, BackedModel, Parsable):
    """
    The occurrence of a yearly date Trigger an Enrollment was made for: its anniversary year
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The recurrence property
    recurrence: Optional[YearlyEnrollmentOccurrence_recurrence] = None
    # The anniversary year: the year of the date the Trigger's offset counts from
    year: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> YearlyEnrollmentOccurrence:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: YearlyEnrollmentOccurrence
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return YearlyEnrollmentOccurrence()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .yearly_enrollment_occurrence_recurrence import YearlyEnrollmentOccurrence_recurrence

        from .yearly_enrollment_occurrence_recurrence import YearlyEnrollmentOccurrence_recurrence

        fields: dict[str, Callable[[Any], None]] = {
            "recurrence": lambda n : setattr(self, 'recurrence', n.get_enum_value(YearlyEnrollmentOccurrence_recurrence)),
            "year": lambda n : setattr(self, 'year', n.get_int_value()),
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
        writer.write_enum_value("recurrence", self.recurrence)
        writer.write_int_value("year", self.year)
        writer.write_additional_data_value(self.additional_data)
    

