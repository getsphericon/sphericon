from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .consent_history_entry import ConsentHistoryEntry
    from .destination_consent_history_destination import DestinationConsentHistory_destination

@dataclass
class DestinationConsentHistory(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Consent history of one Destination of the Contact's on a Channel, current or past
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Whether the Contact holds the Destination now: false for an address an Update replaced or a key a Merge dropped
    current: Optional[bool] = None
    # The Destination: an email address, a number in E.164, a Telegram user id; null on `telegram` for facts of a Telegram user the Contact has no chat with and no row names
    destination: Optional[DestinationConsentHistory_destination] = None
    # The Destination's facts in the order they occurred
    entries: Optional[list[ConsentHistoryEntry]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> DestinationConsentHistory:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: DestinationConsentHistory
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return DestinationConsentHistory()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .consent_history_entry import ConsentHistoryEntry
        from .destination_consent_history_destination import DestinationConsentHistory_destination

        from .consent_history_entry import ConsentHistoryEntry
        from .destination_consent_history_destination import DestinationConsentHistory_destination

        fields: dict[str, Callable[[Any], None]] = {
            "current": lambda n : setattr(self, 'current', n.get_bool_value()),
            "destination": lambda n : setattr(self, 'destination', n.get_object_value(DestinationConsentHistory_destination)),
            "entries": lambda n : setattr(self, 'entries', n.get_collection_of_object_values(ConsentHistoryEntry)),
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
        writer.write_bool_value("current", self.current)
        writer.write_object_value("destination", self.destination)
        writer.write_collection_of_object_values("entries", self.entries)
        writer.write_additional_data_value(self.additional_data)
    

