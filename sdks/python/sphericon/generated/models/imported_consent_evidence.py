from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .timestamp import Timestamp

@dataclass
class ImportedConsentEvidence(BackedModel, Parsable):
    """
    The evidence of consent collected outside sphericon (ADR 0077), with when the person gave it (ADR 0154)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The brand the person agreed to hear from
    brand: Optional[str] = None
    # When the person gave the consent; now when omitted. A time in the future is taken as now. Consent given before the destination last withdrew it changes nothing
    occurred_at: Optional[Timestamp] = None
    # Where the consent was collected: a form, a page, a checkout, a verification service
    source: Optional[str] = None
    # The consent wording the person was shown and agreed to
    wording: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ImportedConsentEvidence:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ImportedConsentEvidence
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ImportedConsentEvidence()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .timestamp import Timestamp

        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "brand": lambda n : setattr(self, 'brand', n.get_str_value()),
            "occurredAt": lambda n : setattr(self, 'occurred_at', n.get_object_value(Timestamp)),
            "source": lambda n : setattr(self, 'source', n.get_str_value()),
            "wording": lambda n : setattr(self, 'wording', n.get_str_value()),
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
        writer.write_str_value("brand", self.brand)
        writer.write_object_value("occurredAt", self.occurred_at)
        writer.write_str_value("source", self.source)
        writer.write_str_value("wording", self.wording)
    

