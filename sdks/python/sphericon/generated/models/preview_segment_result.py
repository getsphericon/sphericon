from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class PreviewSegmentResult(AdditionalDataHolder, BackedModel, Parsable):
    """
    Result of a segment preview
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Number of contacts matching the condition, before Suppression and Unsubscribe
    count: Optional[int] = None
    # Number of matching contacts a Broadcast on the asked Channel would take now: those with aDestination on it that is neither suppressed nor unsubscribed (on Telegram, an eligible Bindingon the routed Integration). The figure Schedule answers too. Absent unless a channel was given.
    recipients: Optional[int] = None
    # Number of contacts the condition leaves out because their engagement is unknown: it counts theiropens or clicks, and their Destination on that Channel is not tracked now (its Engagementtracking consent, else the Workspace's default). They match neither the test nor its negation.
    unknown_engagement: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> PreviewSegmentResult:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: PreviewSegmentResult
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return PreviewSegmentResult()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "count": lambda n : setattr(self, 'count', n.get_int_value()),
            "recipients": lambda n : setattr(self, 'recipients', n.get_int_value()),
            "unknownEngagement": lambda n : setattr(self, 'unknown_engagement', n.get_int_value()),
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
        writer.write_int_value("count", self.count)
        writer.write_int_value("recipients", self.recipients)
        writer.write_int_value("unknownEngagement", self.unknown_engagement)
        writer.write_additional_data_value(self.additional_data)
    

