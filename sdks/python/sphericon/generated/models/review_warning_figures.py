from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class ReviewWarningFigures(AdditionalDataHolder, BackedModel, Parsable):
    """
    The figures behind a warning; each is present for the warnings it is about
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The most messages the sending domain sent in one day over the last 90 days, in the workspace's time zone, test sends left out; zero without history (`volume_jump`)
    busiest_day: Optional[int] = None
    # When the send cap would have let the broadcast out in full (`send_cap`)
    finishes_at: Optional[datetime.datetime] = None
    # The messages per 24 hours the send cap lets out (`send_cap`)
    per_day: Optional[int] = None
    # The recipients the broadcast would take now (`send_cap`, `volume_jump`)
    recipients: Optional[int] = None
    # The sending domain the broadcast goes out from (`volume_jump`)
    sending_domain: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ReviewWarningFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ReviewWarningFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ReviewWarningFigures()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "busiestDay": lambda n : setattr(self, 'busiest_day', n.get_int_value()),
            "finishesAt": lambda n : setattr(self, 'finishes_at', n.get_datetime_value()),
            "perDay": lambda n : setattr(self, 'per_day', n.get_int_value()),
            "recipients": lambda n : setattr(self, 'recipients', n.get_int_value()),
            "sendingDomain": lambda n : setattr(self, 'sending_domain', n.get_str_value()),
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
        writer.write_int_value("busiestDay", self.busiest_day)
        writer.write_datetime_value("finishesAt", self.finishes_at)
        writer.write_int_value("perDay", self.per_day)
        writer.write_int_value("recipients", self.recipients)
        writer.write_str_value("sendingDomain", self.sending_domain)
        writer.write_additional_data_value(self.additional_data)
    

