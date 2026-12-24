from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .confirmation_provenance import ConfirmationProvenance
    from .destination_confirmation_brand import DestinationConfirmation_brand
    from .destination_confirmation_source import DestinationConfirmation_source
    from .destination_confirmation_wording import DestinationConfirmation_wording

@dataclass
class DestinationConfirmation(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Confirmation a Destination holds (ADR 0077): when and how it consented, with the evidence an imported one carries
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The brand the person agreed to hear from, as an import or the API brought it; null when the Confirmation carries no evidence
    brand: Optional[DestinationConfirmation_brand] = None
    # Whether it was given through a link of a Captured message: it then counts only for sends that a Test inbox captures
    captured: Optional[bool] = None
    # When the person consented
    confirmed_at: Optional[datetime.datetime] = None
    # How the consent was obtained
    provenance: Optional[ConfirmationProvenance] = None
    # Where the consent was collected, as an import or the API brought it; null when the Confirmation carries no evidence
    source: Optional[DestinationConfirmation_source] = None
    # The consent wording the person was shown, as an import or the API brought it; null when the Confirmation carries no evidence
    wording: Optional[DestinationConfirmation_wording] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> DestinationConfirmation:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: DestinationConfirmation
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return DestinationConfirmation()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .confirmation_provenance import ConfirmationProvenance
        from .destination_confirmation_brand import DestinationConfirmation_brand
        from .destination_confirmation_source import DestinationConfirmation_source
        from .destination_confirmation_wording import DestinationConfirmation_wording

        from .confirmation_provenance import ConfirmationProvenance
        from .destination_confirmation_brand import DestinationConfirmation_brand
        from .destination_confirmation_source import DestinationConfirmation_source
        from .destination_confirmation_wording import DestinationConfirmation_wording

        fields: dict[str, Callable[[Any], None]] = {
            "brand": lambda n : setattr(self, 'brand', n.get_object_value(DestinationConfirmation_brand)),
            "captured": lambda n : setattr(self, 'captured', n.get_bool_value()),
            "confirmedAt": lambda n : setattr(self, 'confirmed_at', n.get_datetime_value()),
            "provenance": lambda n : setattr(self, 'provenance', n.get_enum_value(ConfirmationProvenance)),
            "source": lambda n : setattr(self, 'source', n.get_object_value(DestinationConfirmation_source)),
            "wording": lambda n : setattr(self, 'wording', n.get_object_value(DestinationConfirmation_wording)),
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
        writer.write_object_value("brand", self.brand)
        writer.write_bool_value("captured", self.captured)
        writer.write_datetime_value("confirmedAt", self.confirmed_at)
        writer.write_enum_value("provenance", self.provenance)
        writer.write_object_value("source", self.source)
        writer.write_object_value("wording", self.wording)
        writer.write_additional_data_value(self.additional_data)
    

