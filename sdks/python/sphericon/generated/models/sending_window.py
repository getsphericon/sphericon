from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .country_code import CountryCode
    from .sending_window_channel import SendingWindowChannel
    from .sending_window_hours import SendingWindowHours

@dataclass
class SendingWindow(AdditionalDataHolder, BackedModel, Parsable):
    """
    One of the Workspace's Sending windows (ADR 0134): the hours of each day of the week, in therecipient's local time, in which a marketing message on the Channel may go out; a day it does notlist stays closed. A window with a country is for the numbers of that country and outranks theChannel's own. It opens at least once a week.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Channel it holds
    channel: Optional[SendingWindowChannel] = None
    # The country of the numbers it is for; null for every number on the Channel
    country: Optional[CountryCode] = None
    # The hours it is open, at most one entry per day
    hours: Optional[list[SendingWindowHours]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SendingWindow:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SendingWindow
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SendingWindow()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .country_code import CountryCode
        from .sending_window_channel import SendingWindowChannel
        from .sending_window_hours import SendingWindowHours

        from .country_code import CountryCode
        from .sending_window_channel import SendingWindowChannel
        from .sending_window_hours import SendingWindowHours

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(SendingWindowChannel)),
            "country": lambda n : setattr(self, 'country', n.get_object_value(CountryCode)),
            "hours": lambda n : setattr(self, 'hours', n.get_collection_of_object_values(SendingWindowHours)),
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
        writer.write_enum_value("channel", self.channel)
        writer.write_object_value("country", self.country)
        writer.write_collection_of_object_values("hours", self.hours)
        writer.write_additional_data_value(self.additional_data)
    

