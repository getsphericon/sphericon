from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_period_results_average_duration_seconds_member1 import AutomationPeriodResults_averageDurationSecondsMember1

@dataclass
class AutomationPeriodResults_averageDurationSeconds(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes AutomationPeriodResults_averageDurationSecondsMember1, int
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type AutomationPeriodResults_averageDurationSecondsMember1
    automation_period_results_average_duration_seconds_member1: Optional[AutomationPeriodResults_averageDurationSecondsMember1] = None
    # Composed type representation for type int
    int64: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationPeriodResults_averageDurationSeconds:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationPeriodResults_averageDurationSeconds
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = AutomationPeriodResults_averageDurationSeconds()
        if int64_value := parse_node.get_int_value():
            result.int64 = int64_value
        else:
            from .automation_period_results_average_duration_seconds_member1 import AutomationPeriodResults_averageDurationSecondsMember1

            result.automation_period_results_average_duration_seconds_member1 = AutomationPeriodResults_averageDurationSecondsMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_period_results_average_duration_seconds_member1 import AutomationPeriodResults_averageDurationSecondsMember1

        if self.automation_period_results_average_duration_seconds_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.automation_period_results_average_duration_seconds_member1)
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.int64:
            writer.write_int_value(None, self.int64)
        else:
            writer.write_object_value(None, self.automation_period_results_average_duration_seconds_member1)
    

