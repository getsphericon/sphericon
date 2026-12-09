from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .email_block import EmailBlock
    from .json_object import JsonObject

@dataclass
class EmailSchemaResult(AdditionalDataHolder, BackedModel, Parsable):
    """
    The email's document and style described to an agent (ADR 0218): what it writes as `doc` and`style`
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The JSON Schema (draft 2020-12) of the document: BlockNote's `Block[]` restricted to theEmail blocks, their props, inline content and styles
    document: Optional[JsonObject] = None
    # A valid document to start from
    example: Optional[list[EmailBlock]] = None
    # What the schemas leave to words: their custom formats (`link-url`, `image-url`,`variable-name`) and the limits of a document
    rules: Optional[list[str]] = None
    # The JSON Schema (draft 2020-12) of the message's style
    style: Optional[JsonObject] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EmailSchemaResult:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EmailSchemaResult
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EmailSchemaResult()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .email_block import EmailBlock
        from .json_object import JsonObject

        from .email_block import EmailBlock
        from .json_object import JsonObject

        fields: dict[str, Callable[[Any], None]] = {
            "document": lambda n : setattr(self, 'document', n.get_object_value(JsonObject)),
            "example": lambda n : setattr(self, 'example', n.get_collection_of_object_values(EmailBlock)),
            "rules": lambda n : setattr(self, 'rules', n.get_collection_of_primitive_values(str)),
            "style": lambda n : setattr(self, 'style', n.get_object_value(JsonObject)),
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
        writer.write_object_value("document", self.document)
        writer.write_collection_of_object_values("example", self.example)
        writer.write_collection_of_primitive_values("rules", self.rules)
        writer.write_object_value("style", self.style)
        writer.write_additional_data_value(self.additional_data)
    

