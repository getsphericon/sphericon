from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .author import Author
    from .review_host import ReviewHost
    from .review_refusal import ReviewRefusal
    from .review_warning import ReviewWarning

@dataclass
class BroadcastReview(AdditionalDataHolder, BackedModel, Parsable):
    """
    What a person approves when they schedule or send a broadcast (ADR 0132, ADR 0272): who wrote it since it was last scheduled or sent, who last changed its segment, how many recipients it would take and every reason Schedule would refuse it now. It is answered for any broadcast that can be read, ready or not, and sends nothing.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Every author of a change to the broadcast since it was last scheduled or sent, earliest first
    authors: Optional[list[Author]] = None
    # Every host the broadcast's links and images reach, each once and by name, then the links whose host is decided per recipient
    hosts: Optional[list[ReviewHost]] = None
    # The recipients the broadcast would take now, the count Schedule answers (ADR 0149): absent while no audience is chosen or the audience cannot be counted
    recipients: Optional[int] = None
    # Every reason Schedule and Send would refuse the broadcast now, each with the code Schedule refuses with; empty for a broadcast that is ready
    refusals: Optional[list[ReviewRefusal]] = None
    # The broadcast's revision the review was computed on (ADR 0119): Schedule and Send name the revision they approve
    revision: Optional[int] = None
    # Who last changed the segment the broadcast is sent to: its author with the latest write. Absent while no segment is chosen or when nobody wrote the segment
    segment_author: Optional[Author] = None
    # The version of the segment `recipients` was counted on, the one Schedule would pin (ADR 0316): absent while no segment is chosen
    segment_version: Optional[int] = None
    # Everything the broadcast would go out with that deserves a look and blocks nothing (ADR 0272): the content checks of an email, the send cap, a jump in the sending domain's volume. Empty for a broadcast with none, and always for a channel other than email beyond the send cap
    warnings: Optional[list[ReviewWarning]] = None
    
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
        from .review_refusal import ReviewRefusal
        from .review_warning import ReviewWarning

        from .author import Author
        from .review_host import ReviewHost
        from .review_refusal import ReviewRefusal
        from .review_warning import ReviewWarning

        fields: dict[str, Callable[[Any], None]] = {
            "authors": lambda n : setattr(self, 'authors', n.get_collection_of_object_values(Author)),
            "hosts": lambda n : setattr(self, 'hosts', n.get_collection_of_object_values(ReviewHost)),
            "recipients": lambda n : setattr(self, 'recipients', n.get_int_value()),
            "refusals": lambda n : setattr(self, 'refusals', n.get_collection_of_object_values(ReviewRefusal)),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "segmentAuthor": lambda n : setattr(self, 'segment_author', n.get_object_value(Author)),
            "segmentVersion": lambda n : setattr(self, 'segment_version', n.get_int_value()),
            "warnings": lambda n : setattr(self, 'warnings', n.get_collection_of_object_values(ReviewWarning)),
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
        writer.write_int_value("recipients", self.recipients)
        writer.write_collection_of_object_values("refusals", self.refusals)
        writer.write_int_value("revision", self.revision)
        writer.write_object_value("segmentAuthor", self.segment_author)
        writer.write_int_value("segmentVersion", self.segment_version)
        writer.write_collection_of_object_values("warnings", self.warnings)
        writer.write_additional_data_value(self.additional_data)
    

