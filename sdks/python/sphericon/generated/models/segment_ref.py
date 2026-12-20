from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .timestamp import Timestamp

@dataclass
class SegmentRef(AdditionalDataHolder, BackedModel, Parsable):
    """
    A segment as a use of it names it (ADR 0316): a broadcast's audience or an automation's Segment entry trigger. Read live from the segment, so a rename or a new version shows at once; the use keeps no copy of it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When the segment was archived; null while it is not. An archived segment cannot be chosen anew, and a use that pinned one of its versions goes on reading it
    archived_at: Optional[Timestamp] = None
    # Unique identifier of the segment
    id: Optional[str] = None
    # The segment's current name
    name: Optional[str] = None
    # The number of the segment's latest version: a use that pinned an older one is behind it
    version: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SegmentRef:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SegmentRef
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SegmentRef()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .timestamp import Timestamp

        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "archivedAt": lambda n : setattr(self, 'archived_at', n.get_object_value(Timestamp)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "version": lambda n : setattr(self, 'version', n.get_int_value()),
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
        writer.write_object_value("archivedAt", self.archived_at)
        writer.write_str_value("id", self.id)
        writer.write_str_value("name", self.name)
        writer.write_int_value("version", self.version)
        writer.write_additional_data_value(self.additional_data)
    

