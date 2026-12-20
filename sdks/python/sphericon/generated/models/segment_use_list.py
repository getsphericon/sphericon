from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .segment_use import SegmentUse

@dataclass
class SegmentUseList(AdditionalDataHolder, BackedModel, Parsable):
    """
    Where a segment is used (ADR 0316): the scheduled and sending broadcasts, the automations whose live version pins it and the published on-site forms, each with the version it pinned. A sent broadcast, an inactive automation and an unpublished form are not listed. Ordered by kind, then id.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The items property
    items: Optional[list[SegmentUse]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SegmentUseList:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SegmentUseList
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SegmentUseList()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .segment_use import SegmentUse

        from .segment_use import SegmentUse

        fields: dict[str, Callable[[Any], None]] = {
            "items": lambda n : setattr(self, 'items', n.get_collection_of_object_values(SegmentUse)),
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
        writer.write_collection_of_object_values("items", self.items)
        writer.write_additional_data_value(self.additional_data)
    

