from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class PostalAddress(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Workspace’s physical mailing address in the layout of its country (ADR 0183).
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # ISO 3166-1 alpha-2 country code
    country: Optional[str] = None
    # First address line
    line1: Optional[str] = None
    # Second address line
    line2: Optional[str] = None
    # Third address line
    line3: Optional[str] = None
    # City or town
    locality: Optional[str] = None
    # Postal code
    postal_code: Optional[str] = None
    # Region code where the country lists regions, otherwise its name
    region: Optional[str] = None
    # District or neighborhood
    sublocality: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> PostalAddress:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: PostalAddress
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return PostalAddress()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "country": lambda n : setattr(self, 'country', n.get_str_value()),
            "line1": lambda n : setattr(self, 'line1', n.get_str_value()),
            "line2": lambda n : setattr(self, 'line2', n.get_str_value()),
            "line3": lambda n : setattr(self, 'line3', n.get_str_value()),
            "locality": lambda n : setattr(self, 'locality', n.get_str_value()),
            "postalCode": lambda n : setattr(self, 'postal_code', n.get_str_value()),
            "region": lambda n : setattr(self, 'region', n.get_str_value()),
            "sublocality": lambda n : setattr(self, 'sublocality', n.get_str_value()),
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
        writer.write_str_value("country", self.country)
        writer.write_str_value("line1", self.line1)
        writer.write_str_value("line2", self.line2)
        writer.write_str_value("line3", self.line3)
        writer.write_str_value("locality", self.locality)
        writer.write_str_value("postalCode", self.postal_code)
        writer.write_str_value("region", self.region)
        writer.write_str_value("sublocality", self.sublocality)
        writer.write_additional_data_value(self.additional_data)
    

