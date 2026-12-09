from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

@dataclass
class AutomationWaitUntilFigures(AdditionalDataHolder, BackedModel, Parsable):
    """
    The enrollments that went on at once from one Wait until on a date instead of waiting, by why:read from what each kept when it reached the Step, counted on the moment it left it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Its moment lay more than 366 days ahead, such as a yearly date whose value is itself in thefuture
    beyond_bound: Optional[int] = None
    # The contact held no date in the field, or a value that is no date
    no_date: Optional[int] = None
    # Its moment had passed: a once date before the arrival
    past: Optional[int] = None
    # The Wait until's Step id, the same in every version
    step_id: Optional[UUID] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationWaitUntilFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationWaitUntilFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationWaitUntilFigures()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "beyondBound": lambda n : setattr(self, 'beyond_bound', n.get_int_value()),
            "noDate": lambda n : setattr(self, 'no_date', n.get_int_value()),
            "past": lambda n : setattr(self, 'past', n.get_int_value()),
            "stepId": lambda n : setattr(self, 'step_id', n.get_uuid_value()),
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
        writer.write_int_value("beyondBound", self.beyond_bound)
        writer.write_int_value("noDate", self.no_date)
        writer.write_int_value("past", self.past)
        writer.write_uuid_value("stepId", self.step_id)
        writer.write_additional_data_value(self.additional_data)
    

