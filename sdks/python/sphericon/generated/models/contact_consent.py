from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .channel_consent import ChannelConsent
    from .consent_automation import ConsentAutomation
    from .consent_broadcast import ConsentBroadcast
    from .consent_topic import ConsentTopic

@dataclass
class ContactConsent(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Contact's consent on every Channel it has, or had, a Destination on
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Every Automation a Sending source or a message of the read names, by id, so a reader names them without reading each
    automations: Optional[list[ConsentAutomation]] = None
    # Every Broadcast a message of the read names, by id
    broadcasts: Optional[list[ConsentBroadcast]] = None
    # One entry per Channel the Contact has a Destination on, or had one whose consent facts are kept, in the order email, sms, telegram; empty when it has none. An entry of a Channel the Contact has no Destination on now reads `none` with only its history
    channels: Optional[list[ChannelConsent]] = None
    # Every Topic a Sending source of the read names, by id, with the name it has now
    topics: Optional[list[ConsentTopic]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactConsent:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactConsent
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactConsent()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .channel_consent import ChannelConsent
        from .consent_automation import ConsentAutomation
        from .consent_broadcast import ConsentBroadcast
        from .consent_topic import ConsentTopic

        from .channel_consent import ChannelConsent
        from .consent_automation import ConsentAutomation
        from .consent_broadcast import ConsentBroadcast
        from .consent_topic import ConsentTopic

        fields: dict[str, Callable[[Any], None]] = {
            "automations": lambda n : setattr(self, 'automations', n.get_collection_of_object_values(ConsentAutomation)),
            "broadcasts": lambda n : setattr(self, 'broadcasts', n.get_collection_of_object_values(ConsentBroadcast)),
            "channels": lambda n : setattr(self, 'channels', n.get_collection_of_object_values(ChannelConsent)),
            "topics": lambda n : setattr(self, 'topics', n.get_collection_of_object_values(ConsentTopic)),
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
        writer.write_collection_of_object_values("automations", self.automations)
        writer.write_collection_of_object_values("broadcasts", self.broadcasts)
        writer.write_collection_of_object_values("channels", self.channels)
        writer.write_collection_of_object_values("topics", self.topics)
        writer.write_additional_data_value(self.additional_data)
    

