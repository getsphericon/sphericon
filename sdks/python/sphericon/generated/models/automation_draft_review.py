from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .author import Author
    from .automation_structural_warning import AutomationStructuralWarning
    from .review_host import ReviewHost

@dataclass
class AutomationDraftReview(AdditionalDataHolder, BackedModel, Parsable):
    """
    What a person approves when they publish an automation (ADR 0132): who wrote its draft since it was last published, and the hosts it reaches. It warns and never blocks.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Every author of a change to the automation's draft since it was last published, earliest first; none when it has no draft
    authors: Optional[list[Author]] = None
    # Every host the links and images of the draft's messages reach (the live version's when it has no draft), and the host of every HTTP step URL the draft adds against the live version, each once and by name, then the links whose host is decided per recipient. An HTTP step shows only its host, never its URL
    hosts: Optional[list[ReviewHost]] = None
    # The automation's revision the review was computed on (ADR 0119): Publish names the revision it approves
    revision: Optional[int] = None
    # Structural warnings of the definition this review would publish. A warning alone never blocks Publish.
    structural_warnings: Optional[list[AutomationStructuralWarning]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationDraftReview:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationDraftReview
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationDraftReview()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .author import Author
        from .automation_structural_warning import AutomationStructuralWarning
        from .review_host import ReviewHost

        from .author import Author
        from .automation_structural_warning import AutomationStructuralWarning
        from .review_host import ReviewHost

        fields: dict[str, Callable[[Any], None]] = {
            "authors": lambda n : setattr(self, 'authors', n.get_collection_of_object_values(Author)),
            "hosts": lambda n : setattr(self, 'hosts', n.get_collection_of_object_values(ReviewHost)),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "structuralWarnings": lambda n : setattr(self, 'structural_warnings', n.get_collection_of_object_values(AutomationStructuralWarning)),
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
        writer.write_collection_of_object_values("structuralWarnings", self.structural_warnings)
        writer.write_additional_data_value(self.additional_data)
    

