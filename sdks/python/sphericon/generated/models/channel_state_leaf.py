from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .channel_state import ChannelState
    from .channel_state_channel import ChannelStateChannel
    from .channel_state_leaf_kind import ChannelStateLeaf_kind
    from .channel_state_operator import ChannelStateOperator

@dataclass
class ChannelStateLeaf(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of the Contact's Channel state on one Channel (ADR 0213), read live as a Broadcast meetsit: is holds where the state is one of `states`, isNot where it is none of them, so a test and itsnegation split every Contact. A Contact without a Destination on the Channel is `none`; on Telegrama Contact reads as its chat that fares best. A phone that can be texted is `sms is may_receive`, aTelegram chat bound `telegram isNot none`.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Channel whose state is tested
    channel: Optional[ChannelStateChannel] = None
    # The kind property
    kind: Optional[ChannelStateLeaf_kind] = None
    # Whether the state is one of the states, or none of them
    operator: Optional[ChannelStateOperator] = None
    # The states compared with
    states: Optional[list[ChannelState]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ChannelStateLeaf:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ChannelStateLeaf
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ChannelStateLeaf()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .channel_state import ChannelState
        from .channel_state_channel import ChannelStateChannel
        from .channel_state_leaf_kind import ChannelStateLeaf_kind
        from .channel_state_operator import ChannelStateOperator

        from .channel_state import ChannelState
        from .channel_state_channel import ChannelStateChannel
        from .channel_state_leaf_kind import ChannelStateLeaf_kind
        from .channel_state_operator import ChannelStateOperator

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(ChannelStateChannel)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(ChannelStateLeaf_kind)),
            "operator": lambda n : setattr(self, 'operator', n.get_enum_value(ChannelStateOperator)),
            "states": lambda n : setattr(self, 'states', n.get_collection_of_enum_values(ChannelState)),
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
        writer.write_enum_value("kind", self.kind)
        writer.write_enum_value("operator", self.operator)
        writer.write_collection_of_enum_values("states", self.states)
        writer.write_additional_data_value(self.additional_data)
    

