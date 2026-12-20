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

@dataclass
class SegmentVersionResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    One state of a segment's condition (ADR 0316): immutable, numbered from 1 within the segment. Saving a changed condition makes the next one; a rename, an archive and a save that changes nothing make none.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Who made the version; null for the first version of a segment that existed before versions were kept, and for a version a job made. Both its times are the version's `createdAt`
    author: Optional[Author] = None
    # The condition of this state: the tree of tests
    condition: Optional[SegmentCondition] = None
    # When the version was made
    created_at: Optional[datetime.datetime] = None
    # The version's number within its segment: 1 for the first state, then 2, 3
    number: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SegmentVersionResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SegmentVersionResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SegmentVersionResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .author import Author
        from .segment_condition import SegmentCondition

        from .author import Author
        from .segment_condition import SegmentCondition

        fields: dict[str, Callable[[Any], None]] = {
            "author": lambda n : setattr(self, 'author', n.get_object_value(Author)),
            "condition": lambda n : setattr(self, 'condition', n.get_object_value(SegmentCondition)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "number": lambda n : setattr(self, 'number', n.get_int_value()),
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
        writer.write_object_value("author", self.author)
        writer.write_object_value("condition", self.condition)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_int_value("number", self.number)
        writer.write_additional_data_value(self.additional_data)
    

