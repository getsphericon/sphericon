from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .author import Author
    from .template_purpose import TemplatePurpose

@dataclass
class TemplateSummary(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Template in the list; its get answers the document
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Every author of a change to the template's name or content since it was made, earliest first (ADR 0132): a template is never approved, so its authors outlast the Schedules of the broadcasts that copy it
    authors: Optional[list[Author]] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # Unique identifier
    id: Optional[str] = None
    # Template name
    name: Optional[str] = None
    # The line an inbox shows after the subject; empty for none
    preview_text: Optional[str] = None
    # What the template is for, fixed when it was created
    purpose: Optional[TemplatePurpose] = None
    # The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`
    revision: Optional[int] = None
    # Default subject line
    subject: Optional[str] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TemplateSummary:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TemplateSummary
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TemplateSummary()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .author import Author
        from .template_purpose import TemplatePurpose

        from .author import Author
        from .template_purpose import TemplatePurpose

        fields: dict[str, Callable[[Any], None]] = {
            "authors": lambda n : setattr(self, 'authors', n.get_collection_of_object_values(Author)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "previewText": lambda n : setattr(self, 'preview_text', n.get_str_value()),
            "purpose": lambda n : setattr(self, 'purpose', n.get_enum_value(TemplatePurpose)),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "subject": lambda n : setattr(self, 'subject', n.get_str_value()),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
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
        writer.write_collection_of_object_values("authors", self.authors)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("id", self.id)
        writer.write_str_value("name", self.name)
        writer.write_str_value("previewText", self.preview_text)
        writer.write_enum_value("purpose", self.purpose)
        writer.write_int_value("revision", self.revision)
        writer.write_str_value("subject", self.subject)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

