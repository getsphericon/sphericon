from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class OrderImportProgress(AdditionalDataHolder, BackedModel, Parsable):
    """
    Saved progress for a Connection's historical order import.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The complete property
    complete: Optional[bool] = None
    # The processed property
    processed: Optional[int] = None
    # The started property
    started: Optional[bool] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> OrderImportProgress:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: OrderImportProgress
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return OrderImportProgress()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "complete": lambda n : setattr(self, 'complete', n.get_bool_value()),
            "processed": lambda n : setattr(self, 'processed', n.get_int_value()),
            "started": lambda n : setattr(self, 'started', n.get_bool_value()),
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
        writer.write_bool_value("complete", self.complete)
        writer.write_int_value("processed", self.processed)
        writer.write_bool_value("started", self.started)
        writer.write_additional_data_value(self.additional_data)
    

