from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .channel_state_channel import ChannelStateChannel
    from .record_opt_out_action_input_type import RecordOptOutActionInput_type
    from .sending_source_input import SendingSourceInput

@dataclass
class RecordOptOutActionInput(BackedModel, Parsable):
    """
    An Action that records an opt-out, as a request writes it. It is checked when saved as the API's create of an Unsubscribe is: `sms` and `telegram` take `everything` only, `email` takes `everything`, `broadcasts`, or an Automation or a Topic of the Workspace, archived or not.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Channel whose Destination opts out
    channel: Optional[ChannelStateChannel] = None
    # What the Contact leaves
    sending_source: Optional[SendingSourceInput] = None
    # The type property
    type: Optional[RecordOptOutActionInput_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RecordOptOutActionInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RecordOptOutActionInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RecordOptOutActionInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .channel_state_channel import ChannelStateChannel
        from .record_opt_out_action_input_type import RecordOptOutActionInput_type
        from .sending_source_input import SendingSourceInput

        from .channel_state_channel import ChannelStateChannel
        from .record_opt_out_action_input_type import RecordOptOutActionInput_type
        from .sending_source_input import SendingSourceInput

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(ChannelStateChannel)),
            "sendingSource": lambda n : setattr(self, 'sending_source', n.get_object_value(SendingSourceInput)),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(RecordOptOutActionInput_type)),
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
        writer.write_object_value("sendingSource", self.sending_source)
        writer.write_enum_value("type", self.type)
    

