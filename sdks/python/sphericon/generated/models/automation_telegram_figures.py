from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_telegram_figures_channel import AutomationTelegramFigures_channel

@dataclass
class AutomationTelegramFigures(AdditionalDataHolder, BackedModel, Parsable):
    """
    Telegram engagement for this Automation.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The channel property
    channel: Optional[AutomationTelegramFigures_channel] = None
    # Human click Events on this Channel, including repeated clicks.
    clicks: Optional[int] = None
    # Outbound messages answered by an opt-out. The count survives a Contact's Erasure.
    unsubscribed: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationTelegramFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationTelegramFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationTelegramFigures()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_telegram_figures_channel import AutomationTelegramFigures_channel

        from .automation_telegram_figures_channel import AutomationTelegramFigures_channel

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(AutomationTelegramFigures_channel)),
            "clicks": lambda n : setattr(self, 'clicks', n.get_int_value()),
            "unsubscribed": lambda n : setattr(self, 'unsubscribed', n.get_int_value()),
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
        writer.write_int_value("clicks", self.clicks)
        writer.write_int_value("unsubscribed", self.unsubscribed)
        writer.write_additional_data_value(self.additional_data)
    

