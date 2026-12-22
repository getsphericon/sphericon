from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class StreamImportProgress(AdditionalDataHolder, BackedModel, Parsable):
    """
    What the run has applied up to its last committed page.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Contacts created, or Events recorded.
    created: Optional[int] = None
    # Order operations processed.
    processed: Optional[int] = None
    # Records left out.
    skipped: Optional[int] = None
    # Contacts updated.
    updated: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> StreamImportProgress:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: StreamImportProgress
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return StreamImportProgress()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "created": lambda n : setattr(self, 'created', n.get_int_value()),
            "processed": lambda n : setattr(self, 'processed', n.get_int_value()),
            "skipped": lambda n : setattr(self, 'skipped', n.get_int_value()),
            "updated": lambda n : setattr(self, 'updated', n.get_int_value()),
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
        writer.write_int_value("created", self.created)
        writer.write_int_value("processed", self.processed)
        writer.write_int_value("skipped", self.skipped)
        writer.write_int_value("updated", self.updated)
        writer.write_additional_data_value(self.additional_data)
    

