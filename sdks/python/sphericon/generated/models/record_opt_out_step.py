from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .channel_state_channel import ChannelStateChannel
    from .record_opt_out_step_type import RecordOptOutStep_type
    from .sending_source import SendingSource

@dataclass
class RecordOptOutStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step that records an Unsubscribe of the Contact's own Destination on a Channel from a Sending source (ADR 0277), exactly as an opt-out by any other route does: an Enrollment in an Automation it leaves ends, a Confirmation that `everything` withdraws is withdrawn, and the same Events follow. It is a Rule's Record opt-out Action with the Step's id beside it, and its `via` is `action`. When the source covers the Automation the Step runs in, the Step completes and the Enrollment ends as exited: no later Step runs. A Contact with no Destination on the Channel is skipped with `no_destination`, and the Enrollment goes on; an opt-out that already stands succeeds and changes nothing. There is no Step that lifts an opt-out.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Channel whose Destination opts out; on Telegram the opt-out covers every bot of the Workspace, as one by any route does
    channel: Optional[ChannelStateChannel] = None
    # The Step's id
    id: Optional[UUID] = None
    # What the Contact leaves
    sending_source: Optional[SendingSource] = None
    # The type property
    type: Optional[RecordOptOutStep_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RecordOptOutStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RecordOptOutStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RecordOptOutStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .channel_state_channel import ChannelStateChannel
        from .record_opt_out_step_type import RecordOptOutStep_type
        from .sending_source import SendingSource

        from .channel_state_channel import ChannelStateChannel
        from .record_opt_out_step_type import RecordOptOutStep_type
        from .sending_source import SendingSource

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(ChannelStateChannel)),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "sendingSource": lambda n : setattr(self, 'sending_source', n.get_object_value(SendingSource)),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(RecordOptOutStep_type)),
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
        writer.write_uuid_value("id", self.id)
        writer.write_object_value("sendingSource", self.sending_source)
        writer.write_enum_value("type", self.type)
        writer.write_additional_data_value(self.additional_data)
    

