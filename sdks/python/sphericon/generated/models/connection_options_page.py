from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connection_option import ConnectionOption

@dataclass
class ConnectionOptionsPage(AdditionalDataHolder, BackedModel, Parsable):
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The nextPageToken property
    next_page_token: Optional[str] = None
    # The options property
    options: Optional[list[ConnectionOption]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConnectionOptionsPage:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConnectionOptionsPage
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ConnectionOptionsPage()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connection_option import ConnectionOption

        from .connection_option import ConnectionOption

        fields: dict[str, Callable[[Any], None]] = {
            "nextPageToken": lambda n : setattr(self, 'next_page_token', n.get_str_value()),
            "options": lambda n : setattr(self, 'options', n.get_collection_of_object_values(ConnectionOption)),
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
        writer.write_str_value("nextPageToken", self.next_page_token)
        writer.write_collection_of_object_values("options", self.options)
        writer.write_additional_data_value(self.additional_data)
    

