from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .inbound_values import InboundValues

@dataclass
class InboundResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Inbound adapter an Integration reads its callbacks with, as saved
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The adapter's name, as the Provider's manifest in the provider catalog lists it
    adapter: Optional[str] = None
    # The names of the secret fields that are rotating: their old value is still accepted
    secrets_retiring: Optional[list[str]] = None
    # The names of the secret fields that have a saved value, which no read shows
    secrets_set: Optional[list[str]] = None
    # The settings that are not secrets, by field name
    values: Optional[InboundValues] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> InboundResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: InboundResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return InboundResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .inbound_values import InboundValues

        from .inbound_values import InboundValues

        fields: dict[str, Callable[[Any], None]] = {
            "adapter": lambda n : setattr(self, 'adapter', n.get_str_value()),
            "secretsRetiring": lambda n : setattr(self, 'secrets_retiring', n.get_collection_of_primitive_values(str)),
            "secretsSet": lambda n : setattr(self, 'secrets_set', n.get_collection_of_primitive_values(str)),
            "values": lambda n : setattr(self, 'values', n.get_object_value(InboundValues)),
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
        writer.write_str_value("adapter", self.adapter)
        writer.write_collection_of_primitive_values("secretsRetiring", self.secrets_retiring)
        writer.write_collection_of_primitive_values("secretsSet", self.secrets_set)
        writer.write_object_value("values", self.values)
        writer.write_additional_data_value(self.additional_data)
    

