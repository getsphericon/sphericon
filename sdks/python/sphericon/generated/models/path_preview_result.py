from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .path_preview_step import PathPreviewStep

@dataclass
class PathPreviewResult(AdditionalDataHolder, BackedModel, Parsable):
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The keyValue property
    key_value: Optional[str] = None
    # The nextOccurrence property
    next_occurrence: Optional[datetime.datetime] = None
    # The steps property
    steps: Optional[list[PathPreviewStep]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> PathPreviewResult:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: PathPreviewResult
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return PathPreviewResult()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .path_preview_step import PathPreviewStep

        from .path_preview_step import PathPreviewStep

        fields: dict[str, Callable[[Any], None]] = {
            "keyValue": lambda n : setattr(self, 'key_value', n.get_str_value()),
            "nextOccurrence": lambda n : setattr(self, 'next_occurrence', n.get_datetime_value()),
            "steps": lambda n : setattr(self, 'steps', n.get_collection_of_object_values(PathPreviewStep)),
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
        writer.write_str_value("keyValue", self.key_value)
        writer.write_datetime_value("nextOccurrence", self.next_occurrence)
        writer.write_collection_of_object_values("steps", self.steps)
        writer.write_additional_data_value(self.additional_data)
    

