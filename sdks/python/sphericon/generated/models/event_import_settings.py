from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_import_progress import EventImportProgress
    from .import_stream_parameters import ImportStreamParameters

@dataclass
class EventImportSettings(AdditionalDataHolder, BackedModel, Parsable):
    """
    Saved configuration and progress of a historical Event stream.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Named string values declared by the Import stream.
    parameters: Optional[ImportStreamParameters] = None
    # Progress committed for a single historical Event stream.
    progress: Optional[EventImportProgress] = None
    # The syncMode property
    sync_mode: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventImportSettings:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventImportSettings
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EventImportSettings()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_import_progress import EventImportProgress
        from .import_stream_parameters import ImportStreamParameters

        from .event_import_progress import EventImportProgress
        from .import_stream_parameters import ImportStreamParameters

        fields: dict[str, Callable[[Any], None]] = {
            "parameters": lambda n : setattr(self, 'parameters', n.get_object_value(ImportStreamParameters)),
            "progress": lambda n : setattr(self, 'progress', n.get_object_value(EventImportProgress)),
            "syncMode": lambda n : setattr(self, 'sync_mode', n.get_str_value()),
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
        writer.write_object_value("parameters", self.parameters)
        writer.write_object_value("progress", self.progress)
        writer.write_str_value("syncMode", self.sync_mode)
        writer.write_additional_data_value(self.additional_data)
    

