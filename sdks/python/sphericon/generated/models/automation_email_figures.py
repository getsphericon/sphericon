from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_email_figures_channel import AutomationEmailFigures_channel
    from .open_count import OpenCount

@dataclass
class AutomationEmailFigures(AdditionalDataHolder, BackedModel, Parsable):
    """
    Email delivery and engagement for this Automation.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Outbound messages with a bounce stamp.
    bounced: Optional[int] = None
    # Outbound messages captured by a Test inbox.
    captured: Optional[int] = None
    # The channel property
    channel: Optional[AutomationEmailFigures_channel] = None
    # Human click Events on this Channel, including repeated clicks.
    clicks: Optional[int] = None
    # Outbound messages with a complaint stamp.
    complained: Optional[int] = None
    # Outbound messages with a provider delivery stamp, excluding Test inbox captures.
    delivered: Optional[int] = None
    # Machine open Events, including repeats.
    machine_opens: Optional[OpenCount] = None
    # Human open Events, including repeats.
    opens: Optional[OpenCount] = None
    # Outbound messages answered by an opt-out. The count survives a Contact's Erasure.
    unsubscribed: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationEmailFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationEmailFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationEmailFigures()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_email_figures_channel import AutomationEmailFigures_channel
        from .open_count import OpenCount

        from .automation_email_figures_channel import AutomationEmailFigures_channel
        from .open_count import OpenCount

        fields: dict[str, Callable[[Any], None]] = {
            "bounced": lambda n : setattr(self, 'bounced', n.get_int_value()),
            "captured": lambda n : setattr(self, 'captured', n.get_int_value()),
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(AutomationEmailFigures_channel)),
            "clicks": lambda n : setattr(self, 'clicks', n.get_int_value()),
            "complained": lambda n : setattr(self, 'complained', n.get_int_value()),
            "delivered": lambda n : setattr(self, 'delivered', n.get_int_value()),
            "machineOpens": lambda n : setattr(self, 'machine_opens', n.get_object_value(OpenCount)),
            "opens": lambda n : setattr(self, 'opens', n.get_object_value(OpenCount)),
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
        writer.write_int_value("bounced", self.bounced)
        writer.write_int_value("captured", self.captured)
        writer.write_enum_value("channel", self.channel)
        writer.write_int_value("clicks", self.clicks)
        writer.write_int_value("complained", self.complained)
        writer.write_int_value("delivered", self.delivered)
        writer.write_object_value("machineOpens", self.machine_opens)
        writer.write_object_value("opens", self.opens)
        writer.write_int_value("unsubscribed", self.unsubscribed)
        writer.write_additional_data_value(self.additional_data)
    

