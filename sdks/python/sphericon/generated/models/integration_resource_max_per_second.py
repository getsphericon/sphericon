from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .integration_resource_max_per_second_member1 import IntegrationResource_maxPerSecondMember1

@dataclass
class IntegrationResource_maxPerSecond(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes int, IntegrationResource_maxPerSecondMember1
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type int
    integer: Optional[int] = None
    # Composed type representation for type IntegrationResource_maxPerSecondMember1
    integration_resource_max_per_second_member1: Optional[IntegrationResource_maxPerSecondMember1] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> IntegrationResource_maxPerSecond:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: IntegrationResource_maxPerSecond
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = IntegrationResource_maxPerSecond()
        if integer_value := parse_node.get_int_value():
            result.integer = integer_value
        else:
            from .integration_resource_max_per_second_member1 import IntegrationResource_maxPerSecondMember1

            result.integration_resource_max_per_second_member1 = IntegrationResource_maxPerSecondMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .integration_resource_max_per_second_member1 import IntegrationResource_maxPerSecondMember1

        if self.integration_resource_max_per_second_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.integration_resource_max_per_second_member1)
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
            writer.write_object_value(None, self.integration_resource_max_per_second_member1)
    

