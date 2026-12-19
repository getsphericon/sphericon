from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .inbound_values import InboundValues

@dataclass
class InboundInput(BackedModel, Parsable):
    """
    The Inbound adapter to read provider callbacks with, and its settings. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The adapter's name, as the Provider's manifest in the provider catalog lists it
    adapter: Optional[str] = None
    # The value of each field of an Inbound adapter, by the property names of the adapter's schema in the provider catalog; a secret is a field the schema marks `writeOnly`
    values: Optional[InboundValues] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> InboundInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: InboundInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return InboundInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .inbound_values import InboundValues

        from .inbound_values import InboundValues

        fields: dict[str, Callable[[Any], None]] = {
            "adapter": lambda n : setattr(self, 'adapter', n.get_str_value()),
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
        writer.write_object_value("values", self.values)
    

