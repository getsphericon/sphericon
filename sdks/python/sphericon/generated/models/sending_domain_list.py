from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .sending_domain_list_next_cursor import SendingDomainList_nextCursor
    from .sending_domain_resource import SendingDomainResource

@dataclass
class SendingDomainList(AdditionalDataHolder, BackedModel, Parsable):
    """
    A page of the Workspace's Sending domains. Newest first with the id as the tiebreaker (ADR 0222); it counts no total: follow `nextCursor` until it is null.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The items property
    items: Optional[list[SendingDomainResource]] = None
    # Pass as `cursor` for the next page; null on the last page
    next_cursor: Optional[SendingDomainList_nextCursor] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SendingDomainList:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SendingDomainList
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SendingDomainList()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .sending_domain_list_next_cursor import SendingDomainList_nextCursor
        from .sending_domain_resource import SendingDomainResource

        from .sending_domain_list_next_cursor import SendingDomainList_nextCursor
        from .sending_domain_resource import SendingDomainResource

        fields: dict[str, Callable[[Any], None]] = {
            "items": lambda n : setattr(self, 'items', n.get_collection_of_object_values(SendingDomainResource)),
            "nextCursor": lambda n : setattr(self, 'next_cursor', n.get_object_value(SendingDomainList_nextCursor)),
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
        writer.write_collection_of_object_values("items", self.items)
        writer.write_object_value("nextCursor", self.next_cursor)
        writer.write_additional_data_value(self.additional_data)
    

