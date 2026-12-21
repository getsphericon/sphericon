from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connection_resource_max_per_second_member1 import ConnectionResource_maxPerSecondMember1

@dataclass
class ConnectionResource_maxPerSecond(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes ConnectionResource_maxPerSecondMember1, int
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type ConnectionResource_maxPerSecondMember1
    connection_resource_max_per_second_member1: Optional[ConnectionResource_maxPerSecondMember1] = None
    # Composed type representation for type int
    integer: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConnectionResource_maxPerSecond:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConnectionResource_maxPerSecond
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = ConnectionResource_maxPerSecond()
        if integer_value := parse_node.get_int_value():
            result.integer = integer_value
        else:
            from .connection_resource_max_per_second_member1 import ConnectionResource_maxPerSecondMember1

            result.connection_resource_max_per_second_member1 = ConnectionResource_maxPerSecondMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connection_resource_max_per_second_member1 import ConnectionResource_maxPerSecondMember1

        if self.connection_resource_max_per_second_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.connection_resource_max_per_second_member1)
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.integer:
            writer.write_int_value(None, self.integer)
        else:
            writer.write_object_value(None, self.connection_resource_max_per_second_member1)
    

