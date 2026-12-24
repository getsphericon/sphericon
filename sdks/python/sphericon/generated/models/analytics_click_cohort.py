from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class AnalyticsClickCohort(AdditionalDataHolder, BackedModel, Parsable):
    """
    The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Clicked ÷ tracked (0–1)
    click_rate: Optional[float] = None
    # Tracked messages a person clicked, each once
    clicked: Optional[int] = None
    # Tracked messages: the denominator of the click rate and, on email, of the open rate
    tracked: Optional[int] = None
    # Broadcast and Automation messages with no tracking, in no rate
    untracked: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AnalyticsClickCohort:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AnalyticsClickCohort
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AnalyticsClickCohort()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "clickRate": lambda n : setattr(self, 'click_rate', n.get_float_value()),
            "clicked": lambda n : setattr(self, 'clicked', n.get_int_value()),
            "tracked": lambda n : setattr(self, 'tracked', n.get_int_value()),
            "untracked": lambda n : setattr(self, 'untracked', n.get_int_value()),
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
        writer.write_float_value("clickRate", self.click_rate)
        writer.write_int_value("clicked", self.clicked)
        writer.write_int_value("tracked", self.tracked)
        writer.write_int_value("untracked", self.untracked)
        writer.write_additional_data_value(self.additional_data)
    

