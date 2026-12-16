from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .consent_channel import ConsentChannel
    from .sending_source_input import SendingSourceInput

@dataclass
class CreateUnsubscribeInput(BackedModel, Parsable):
    """
    Request body for recording an unsubscribe
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    from .consent_channel import ConsentChannel

    # The Channel the destination opted out on; `email` when omitted
    channel: Optional[ConsentChannel] = ConsentChannel("email")
    # What opted out: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (stored in E.164). A Telegram opt-out covers every bot of the Workspace; an SMS opt-out covers every sender of the Workspace
    destination: Optional[str] = None
    # The sending source to opt out of: `broadcasts`, an Automation or a Topic of the Workspace, archived or not, or `everything` (leave entirely). On a Topic, `sendingSource` is `{ "kind": "topic", "topicId": "…" }`. Required on `email`, with no default: a request without it is refused with a validation problem naming `sendingSource`, since `broadcasts` is too little for a person who left all marketing and `everything` too much for one who left a newsletter. Optional on `telegram` and `sms`, where only `everything` (the default) is accepted: a person stops all of the Workspace's messages on the Channel
    sending_source: Optional[SendingSourceInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateUnsubscribeInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateUnsubscribeInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CreateUnsubscribeInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .consent_channel import ConsentChannel
        from .sending_source_input import SendingSourceInput

        from .consent_channel import ConsentChannel
        from .sending_source_input import SendingSourceInput

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(ConsentChannel)),
            "destination": lambda n : setattr(self, 'destination', n.get_str_value()),
            "sendingSource": lambda n : setattr(self, 'sending_source', n.get_object_value(SendingSourceInput)),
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
        writer.write_str_value("destination", self.destination)
        writer.write_object_value("sendingSource", self.sending_source)
    

