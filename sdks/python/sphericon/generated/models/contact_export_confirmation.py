from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class ContactExportConfirmation(AdditionalDataHolder, BackedModel, Parsable):
    """
    A recorded confirmation of a channel destination
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The brand the person agreed to hear from, on a confirmation recorded with its evidence
    brand: Optional[str] = None
    # Channel the confirmation applies to
    channel: Optional[str] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # Address the confirmation applies to
    destination: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # How the confirmation was obtained
    provenance: Optional[str] = None
    # Where the consent was collected, on a confirmation recorded with its evidence
    source: Optional[str] = None
    # The consent wording the person was shown, on a confirmation recorded with its evidence
    wording: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactExportConfirmation:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactExportConfirmation
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactExportConfirmation()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "brand": lambda n : setattr(self, 'brand', n.get_str_value()),
            "channel": lambda n : setattr(self, 'channel', n.get_str_value()),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "destination": lambda n : setattr(self, 'destination', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "provenance": lambda n : setattr(self, 'provenance', n.get_str_value()),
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
        writer.write_str_value("channel", self.channel)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("destination", self.destination)
        writer.write_str_value("id", self.id)
        writer.write_str_value("provenance", self.provenance)
        writer.write_str_value("source", self.source)
        writer.write_str_value("wording", self.wording)
        writer.write_additional_data_value(self.additional_data)
    

