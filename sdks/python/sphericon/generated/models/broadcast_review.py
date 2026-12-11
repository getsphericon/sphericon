from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .author import Author
    from .review_host import ReviewHost

@dataclass
class BroadcastReview(AdditionalDataHolder, BackedModel, Parsable):
    """
    What a person approves when they schedule or send a broadcast (ADR 0132): who wrote it since it was last scheduled or sent, and who last changed its segment. It refuses what Schedule and Send would refuse for the audience and the From: a draft whose audience is not chosen, or an email broadcast whose From is on no verified sending domain, has none.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Every author of a change to the broadcast since it was last scheduled or sent, earliest first
    authors: Optional[list[Author]] = None
    # Every host the broadcast's links and images reach, each once and by name, then the links whose host is decided per recipient
    hosts: Optional[list[ReviewHost]] = None
    # The broadcast's revision the review was computed on (ADR 0119): Schedule and Send name the revision they approve
    revision: Optional[int] = None
    # Who last changed the segment the broadcast is sent to: its author with the latest write. Absent while no segment is chosen or when nobody wrote the segment
    segment_author: Optional[Author] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BroadcastReview:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BroadcastReview
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BroadcastReview()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .author import Author
        from .review_host import ReviewHost

        from .author import Author
        from .review_host import ReviewHost

        fields: dict[str, Callable[[Any], None]] = {
            "authors": lambda n : setattr(self, 'authors', n.get_collection_of_object_values(Author)),
            "hosts": lambda n : setattr(self, 'hosts', n.get_collection_of_object_values(ReviewHost)),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "segmentAuthor": lambda n : setattr(self, 'segment_author', n.get_object_value(Author)),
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
        writer.write_collection_of_object_values("authors", self.authors)
        writer.write_collection_of_object_values("hosts", self.hosts)
        writer.write_int_value("revision", self.revision)
        writer.write_object_value("segmentAuthor", self.segment_author)
        writer.write_additional_data_value(self.additional_data)
    

