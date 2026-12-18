from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_start_action import AutomationStartAction
    from .automation_start_system_selection_kind import AutomationStartSystemSelection_kind
    from .channel_state_channel import ChannelStateChannel

@dataclass
class AutomationStartSystemSelection(AdditionalDataHolder, BackedModel, Parsable):
    """
    A System event selected to start an Automation. All applicable Channels are selected by default.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # System Event actions eligible to start an Automation on at least one Channel.
    action: Optional[AutomationStartAction] = None
    # The channels property
    channels: Optional[list[ChannelStateChannel]] = None
    # The kind property
    kind: Optional[AutomationStartSystemSelection_kind] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationStartSystemSelection:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationStartSystemSelection
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationStartSystemSelection()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_start_action import AutomationStartAction
        from .automation_start_system_selection_kind import AutomationStartSystemSelection_kind
        from .channel_state_channel import ChannelStateChannel

        from .automation_start_action import AutomationStartAction
        from .automation_start_system_selection_kind import AutomationStartSystemSelection_kind
        from .channel_state_channel import ChannelStateChannel

        fields: dict[str, Callable[[Any], None]] = {
            "action": lambda n : setattr(self, 'action', n.get_enum_value(AutomationStartAction)),
            "channels": lambda n : setattr(self, 'channels', n.get_collection_of_enum_values(ChannelStateChannel)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AutomationStartSystemSelection_kind)),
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
        writer.write_additional_data_value(self.additional_data)
    

