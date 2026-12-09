from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_period_results import AutomationPeriodResults
    from .automation_report_period import AutomationReportPeriod
    from .automation_results_point import AutomationResultsPoint

@dataclass
class AutomationResults(AdditionalDataHolder, BackedModel, Parsable):
    """
    An automation's results over a period of Report days, read from its enrollments, with theperiod just before it to compare with
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The period ending today
    current: Optional[AutomationPeriodResults] = None
    # The period the results are read over
    period: Optional[AutomationReportPeriod] = None
    # As many Report days just before it
    previous: Optional[AutomationPeriodResults] = None
    # The current period by Report day, oldest first, a day with nothing at zero
    series: Optional[list[AutomationResultsPoint]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationResults:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationResults
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationResults()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_period_results import AutomationPeriodResults
        from .automation_report_period import AutomationReportPeriod
        from .automation_results_point import AutomationResultsPoint

        from .automation_period_results import AutomationPeriodResults
        from .automation_report_period import AutomationReportPeriod
        from .automation_results_point import AutomationResultsPoint

        fields: dict[str, Callable[[Any], None]] = {
            "current": lambda n : setattr(self, 'current', n.get_object_value(AutomationPeriodResults)),
            "period": lambda n : setattr(self, 'period', n.get_enum_value(AutomationReportPeriod)),
            "previous": lambda n : setattr(self, 'previous', n.get_object_value(AutomationPeriodResults)),
            "series": lambda n : setattr(self, 'series', n.get_collection_of_object_values(AutomationResultsPoint)),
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
        writer.write_object_value("current", self.current)
        writer.write_enum_value("period", self.period)
        writer.write_object_value("previous", self.previous)
        writer.write_collection_of_object_values("series", self.series)
        writer.write_additional_data_value(self.additional_data)
    

