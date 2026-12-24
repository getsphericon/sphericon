from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_property_type import EventPropertyType

@dataclass
class EventPropertyResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    A top-level property seen on the recent Events of an action
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # How many of the sampled Events have the property
    events: Optional[int] = None
    # Up to five of its most frequent values, the most frequent first: short texts, numbers and booleans that at least two of the sampled Events share. Empty when no value repeats, as with an order's number
    examples: Optional[list[str]] = None
    # The property's key
    key: Optional[str] = None
    # Every type its values had, the most frequent first. A test of another type never holds
    types: Optional[list[EventPropertyType]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventPropertyResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventPropertyResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EventPropertyResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_property_type import EventPropertyType

        from .event_property_type import EventPropertyType

        fields: dict[str, Callable[[Any], None]] = {
            "events": lambda n : setattr(self, 'events', n.get_int_value()),
            "examples": lambda n : setattr(self, 'examples', n.get_collection_of_primitive_values(str)),
            "key": lambda n : setattr(self, 'key', n.get_str_value()),
            "types": lambda n : setattr(self, 'types', n.get_collection_of_enum_values(EventPropertyType)),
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
        writer.write_int_value("events", self.events)
        writer.write_collection_of_primitive_values("examples", self.examples)
        writer.write_str_value("key", self.key)
        writer.write_collection_of_enum_values("types", self.types)
        writer.write_additional_data_value(self.additional_data)
    

