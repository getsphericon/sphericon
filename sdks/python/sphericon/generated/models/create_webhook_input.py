from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class CreateWebhookInput(BackedModel, Parsable):
    """
    Request body for creating a webhook endpoint
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Whether the endpoint receives deliveries (default true)
    enabled: Optional[bool] = None
    # Event names to receive. An empty filter receives all Workspace Events.`audit.entry`, `needs_attention.opened` and `needs_attention.resolved` are delivered only when named.
    event_types: Optional[list[str]] = None
    # Destination URL (absolute http or https)
    url: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateWebhookInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateWebhookInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CreateWebhookInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "enabled": lambda n : setattr(self, 'enabled', n.get_bool_value()),
            "eventTypes": lambda n : setattr(self, 'event_types', n.get_collection_of_primitive_values(str)),
            "url": lambda n : setattr(self, 'url', n.get_str_value()),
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
        writer.write_bool_value("enabled", self.enabled)
        writer.write_collection_of_primitive_values("eventTypes", self.event_types)
        writer.write_str_value("url", self.url)
    

