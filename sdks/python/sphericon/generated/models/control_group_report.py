from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .control_group_period_report import ControlGroupPeriodReport

@dataclass
class ControlGroupReport(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Control group report (ADR 0163): every period, the one that runs first, then the earlierones newest first. Credited revenue (ADR 0064) is a figure of its own and is not compared here:the comparison measures what the marketing adds beyond the Orders that would come anyway.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The periods; empty while the Control group was never turned on
    periods: Optional[list[ControlGroupPeriodReport]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ControlGroupReport:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ControlGroupReport
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ControlGroupReport()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .control_group_period_report import ControlGroupPeriodReport

        from .control_group_period_report import ControlGroupPeriodReport

        fields: dict[str, Callable[[Any], None]] = {
            "periods": lambda n : setattr(self, 'periods', n.get_collection_of_object_values(ControlGroupPeriodReport)),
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
        writer.write_collection_of_object_values("periods", self.periods)
        writer.write_additional_data_value(self.additional_data)
    

