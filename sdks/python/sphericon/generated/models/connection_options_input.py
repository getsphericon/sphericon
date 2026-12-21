from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .integration_channel import IntegrationChannel
    from .integration_option_dependencies import IntegrationOptionDependencies

@dataclass
class ConnectionOptionsInput(BackedModel, Parsable):
    """
    Search the available sender resources on this account.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Channel whose sender settings declare this option.
    channel: Optional[IntegrationChannel] = None
    # The upstream settings that determine the available resources.
    dependencies: Optional[IntegrationOptionDependencies] = None
    # The property in the Channel's sender schema that declares the source.
    field: Optional[str] = None
    # The pageToken property
    page_token: Optional[str] = None
    # The search property
    search: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConnectionOptionsInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConnectionOptionsInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ConnectionOptionsInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .integration_channel import IntegrationChannel
        from .integration_option_dependencies import IntegrationOptionDependencies

        from .integration_channel import IntegrationChannel
        from .integration_option_dependencies import IntegrationOptionDependencies

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(IntegrationChannel)),
            "dependencies": lambda n : setattr(self, 'dependencies', n.get_object_value(IntegrationOptionDependencies)),
            "field": lambda n : setattr(self, 'field', n.get_str_value()),
            "pageToken": lambda n : setattr(self, 'page_token', n.get_str_value()),
            "search": lambda n : setattr(self, 'search', n.get_str_value()),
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
        writer.write_enum_value("channel", self.channel)
        writer.write_object_value("dependencies", self.dependencies)
        writer.write_str_value("field", self.field)
        writer.write_str_value("pageToken", self.page_token)
        writer.write_str_value("search", self.search)
    

