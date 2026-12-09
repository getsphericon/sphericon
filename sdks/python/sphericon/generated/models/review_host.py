from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .host_use import HostUse

@dataclass
class ReviewHost(AdditionalDataHolder, BackedModel, Parsable):
    """
    A host a message reaches or an HTTP call is made to, or a link whose host is decided per recipient (ADR 0132)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The host: lower case, in its ASCII form, without a port; absent for a link whose host is decided per recipient
    host: Optional[str] = None
    # Whether the Workspace never sent to the host in a send a person confirmed, and it is none of its Sending or Tracking domains; false for a link whose host is decided per recipient
    new: Optional[bool] = None
    # The URL as written, with its merge tag, for a link whose host is decided per recipient; absent for a host
    url: Optional[str] = None
    # What uses the host: a link, an image, an HTTP call, or several of them
    uses: Optional[list[HostUse]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ReviewHost:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ReviewHost
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ReviewHost()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .host_use import HostUse

        from .host_use import HostUse

        fields: dict[str, Callable[[Any], None]] = {
            "host": lambda n : setattr(self, 'host', n.get_str_value()),
            "new": lambda n : setattr(self, 'new', n.get_bool_value()),
            "url": lambda n : setattr(self, 'url', n.get_str_value()),
            "uses": lambda n : setattr(self, 'uses', n.get_collection_of_enum_values(HostUse)),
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
        writer.write_str_value("host", self.host)
        writer.write_bool_value("new", self.new)
        writer.write_str_value("url", self.url)
        writer.write_collection_of_enum_values("uses", self.uses)
        writer.write_additional_data_value(self.additional_data)
    

