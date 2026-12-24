from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .opt_out_via import OptOutVia
    from .sending_source import SendingSource

@dataclass
class ContactExportUnsubscribe(AdditionalDataHolder, BackedModel, Parsable):
    """
    An opt-out of a channel destination
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Channel the opt-out applies to
    channel: Optional[str] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # Address the opt-out applies to
    destination: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # Whether the person returned through a link of a Captured message: the opt-out then lets through only sends that a Test inbox captures, and stands for every other
    returned_by_capture: Optional[bool] = None
    # The sending source (kind of mail) opted out of
    sending_source: Optional[SendingSource] = None
    # How the person stopped; null on an opt-out recorded before every opt-out said how
    via: Optional[OptOutVia] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactExportUnsubscribe:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactExportUnsubscribe
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactExportUnsubscribe()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .opt_out_via import OptOutVia
        from .sending_source import SendingSource

        from .opt_out_via import OptOutVia
        from .sending_source import SendingSource

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_str_value()),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "destination": lambda n : setattr(self, 'destination', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "returnedByCapture": lambda n : setattr(self, 'returned_by_capture', n.get_bool_value()),
            "sendingSource": lambda n : setattr(self, 'sending_source', n.get_object_value(SendingSource)),
            "via": lambda n : setattr(self, 'via', n.get_enum_value(OptOutVia)),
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
        writer.write_str_value("channel", self.channel)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("destination", self.destination)
        writer.write_str_value("id", self.id)
        writer.write_bool_value("returnedByCapture", self.returned_by_capture)
        writer.write_object_value("sendingSource", self.sending_source)
        writer.write_enum_value("via", self.via)
        writer.write_additional_data_value(self.additional_data)
    

