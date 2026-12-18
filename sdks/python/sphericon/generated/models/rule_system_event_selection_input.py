from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .channel_state_channel import ChannelStateChannel
    from .rule_system_event_selection_input_kind import RuleSystemEventSelectionInput_kind
    from .rule_trigger_action import RuleTriggerAction

@dataclass
class RuleSystemEventSelectionInput(BackedModel, Parsable):
    """
    A System Event selection, as a request writes it.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # An available System action that can fire a Rule on at least one Channel.
    action: Optional[RuleTriggerAction] = None
    # The channels property
    channels: Optional[list[ChannelStateChannel]] = None
    # The kind property
    kind: Optional[RuleSystemEventSelectionInput_kind] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RuleSystemEventSelectionInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RuleSystemEventSelectionInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RuleSystemEventSelectionInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .channel_state_channel import ChannelStateChannel
        from .rule_system_event_selection_input_kind import RuleSystemEventSelectionInput_kind
        from .rule_trigger_action import RuleTriggerAction

        from .channel_state_channel import ChannelStateChannel
        from .rule_system_event_selection_input_kind import RuleSystemEventSelectionInput_kind
        from .rule_trigger_action import RuleTriggerAction

        fields: dict[str, Callable[[Any], None]] = {
            "action": lambda n : setattr(self, 'action', n.get_enum_value(RuleTriggerAction)),
            "channels": lambda n : setattr(self, 'channels', n.get_collection_of_enum_values(ChannelStateChannel)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(RuleSystemEventSelectionInput_kind)),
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
        writer.write_enum_value("action", self.action)
        writer.write_collection_of_enum_values("channels", self.channels)
        writer.write_enum_value("kind", self.kind)
    

