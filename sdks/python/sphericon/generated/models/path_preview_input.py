from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .json_object import JsonObject
    from .path_preview_version import PathPreviewVersion
    from .preview_http_samples import PreviewHttpSamples
    from .preview_wait_outcomes import PreviewWaitOutcomes

@dataclass
class PathPreviewInput(BackedModel, Parsable):
    """
    Choices for walking an Automation version for a Contact.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    contact_id: Optional[str] = None
    # Sample Trigger Event properties, including the Enrollment key when configured.
    event_properties: Optional[JsonObject] = None
    # Sample 2xx JSON bodies by HTTP Step name.
    http_samples: Optional[PreviewHttpSamples] = None
    # The version property
    version: Optional[PathPreviewVersion] = None
    # Assumed outcomes by Wait for event Step ID. Unspecified waits time out.
    wait_outcomes: Optional[PreviewWaitOutcomes] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> PathPreviewInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: PathPreviewInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return PathPreviewInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .json_object import JsonObject
        from .path_preview_version import PathPreviewVersion
        from .preview_http_samples import PreviewHttpSamples
        from .preview_wait_outcomes import PreviewWaitOutcomes

        from .json_object import JsonObject
        from .path_preview_version import PathPreviewVersion
        from .preview_http_samples import PreviewHttpSamples
        from .preview_wait_outcomes import PreviewWaitOutcomes

        fields: dict[str, Callable[[Any], None]] = {
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "eventProperties": lambda n : setattr(self, 'event_properties', n.get_object_value(JsonObject)),
            "httpSamples": lambda n : setattr(self, 'http_samples', n.get_object_value(PreviewHttpSamples)),
            "version": lambda n : setattr(self, 'version', n.get_enum_value(PathPreviewVersion)),
            "waitOutcomes": lambda n : setattr(self, 'wait_outcomes', n.get_object_value(PreviewWaitOutcomes)),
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
        writer.write_str_value("contactId", self.contact_id)
        writer.write_object_value("eventProperties", self.event_properties)
        writer.write_object_value("httpSamples", self.http_samples)
        writer.write_enum_value("version", self.version)
        writer.write_object_value("waitOutcomes", self.wait_outcomes)
    

