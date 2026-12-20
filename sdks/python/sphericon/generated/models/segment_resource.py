from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .author import Author
    from .segment_condition import SegmentCondition
    from .timestamp import Timestamp

@dataclass
class SegmentResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    Segment resource
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When the segment was archived; null while it is kept
    archived_at: Optional[Timestamp] = None
    # Every author of a change to the segment's name or condition since it was made, earliest first (ADR 0132): a segment is never approved
    authors: Optional[list[Author]] = None
    # Segment condition: the tree of tests; an empty group matches all contacts
    condition: Optional[SegmentCondition] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # Unique identifier
    id: Optional[str] = None
    # Segment name
    name: Optional[str] = None
    # The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`
    revision: Optional[int] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    # The number of the segment's latest version (ADR 0316): 1 when it is made, the next number for each save that changes its condition. Separate from `revision`, which every write moves
    version: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SegmentResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SegmentResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SegmentResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .author import Author
        from .segment_condition import SegmentCondition
        from .timestamp import Timestamp

        from .author import Author
        from .segment_condition import SegmentCondition
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "archivedAt": lambda n : setattr(self, 'archived_at', n.get_object_value(Timestamp)),
            "authors": lambda n : setattr(self, 'authors', n.get_collection_of_object_values(Author)),
            "condition": lambda n : setattr(self, 'condition', n.get_object_value(SegmentCondition)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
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
        writer.write_collection_of_object_values("authors", self.authors)
        writer.write_object_value("condition", self.condition)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("id", self.id)
        writer.write_str_value("name", self.name)
        writer.write_int_value("revision", self.revision)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_int_value("version", self.version)
        writer.write_additional_data_value(self.additional_data)
    

