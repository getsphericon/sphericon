from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .cname_record_type import CnameRecord_type

@dataclass
class CnameRecord(AdditionalDataHolder, BackedModel, Parsable):
    """
    The CNAME record to publish: `host` must point at `target`
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The host to create the record at
    host: Optional[str] = None
    # The edge host the CNAME must point at
    target: Optional[str] = None
    # The record type (always CNAME)
    type: Optional[CnameRecord_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CnameRecord:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CnameRecord
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CnameRecord()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .cname_record_type import CnameRecord_type

        from .cname_record_type import CnameRecord_type

        fields: dict[str, Callable[[Any], None]] = {
            "host": lambda n : setattr(self, 'host', n.get_str_value()),
            "target": lambda n : setattr(self, 'target', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(CnameRecord_type)),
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
        writer.write_str_value("target", self.target)
        writer.write_enum_value("type", self.type)
        writer.write_additional_data_value(self.additional_data)
    

