from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .attribute_leaf_input import AttributeLeafInput
    from .birthday_leaf_input import BirthdayLeafInput
    from .branch_condition_input import BranchConditionInput
    from .branch_property_leaf_input import BranchPropertyLeafInput
    from .channel_state_leaf_input import ChannelStateLeafInput
    from .custom_field_leaf_input import CustomFieldLeafInput
    from .engagement_tracking_leaf_input import EngagementTrackingLeafInput
    from .event_leaf_input import EventLeafInput
    from .order_leaf_input import OrderLeafInput
    from .step_message_leaf_input import StepMessageLeafInput
    from .tag_leaf_input import TagLeafInput

@dataclass
class BranchConditionNodeInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes AttributeLeafInput, BirthdayLeafInput, BranchConditionInput, BranchPropertyLeafInput, ChannelStateLeafInput, CustomFieldLeafInput, EngagementTrackingLeafInput, EventLeafInput, OrderLeafInput, StepMessageLeafInput, TagLeafInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type AttributeLeafInput
    attribute_leaf_input: Optional[AttributeLeafInput] = None
    # Composed type representation for type BirthdayLeafInput
    birthday_leaf_input: Optional[BirthdayLeafInput] = None
    # Composed type representation for type BranchConditionInput
    branch_condition_input: Optional[BranchConditionInput] = None
    # Composed type representation for type BranchPropertyLeafInput
    branch_property_leaf_input: Optional[BranchPropertyLeafInput] = None
    # Composed type representation for type ChannelStateLeafInput
    channel_state_leaf_input: Optional[ChannelStateLeafInput] = None
    # Composed type representation for type CustomFieldLeafInput
    custom_field_leaf_input: Optional[CustomFieldLeafInput] = None
    # Composed type representation for type EngagementTrackingLeafInput
    engagement_tracking_leaf_input: Optional[EngagementTrackingLeafInput] = None
    # Composed type representation for type EventLeafInput
    event_leaf_input: Optional[EventLeafInput] = None
    # Composed type representation for type OrderLeafInput
    order_leaf_input: Optional[OrderLeafInput] = None
    # Composed type representation for type StepMessageLeafInput
    step_message_leaf_input: Optional[StepMessageLeafInput] = None
    # Composed type representation for type TagLeafInput
    tag_leaf_input: Optional[TagLeafInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BranchConditionNodeInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BranchConditionNodeInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = BranchConditionNodeInput()
        if mapping_value and mapping_value.casefold() == "attribute".casefold():
            from .attribute_leaf_input import AttributeLeafInput

            result.attribute_leaf_input = AttributeLeafInput()
        elif mapping_value and mapping_value.casefold() == "birthday".casefold():
            from .birthday_leaf_input import BirthdayLeafInput

            result.birthday_leaf_input = BirthdayLeafInput()
        elif mapping_value and mapping_value.casefold() == "group".casefold():
            from .branch_condition_input import BranchConditionInput

            result.branch_condition_input = BranchConditionInput()
        elif mapping_value and mapping_value.casefold() == "property".casefold():
            from .branch_property_leaf_input import BranchPropertyLeafInput

            result.branch_property_leaf_input = BranchPropertyLeafInput()
        elif mapping_value and mapping_value.casefold() == "channelState".casefold():
            from .channel_state_leaf_input import ChannelStateLeafInput

            result.channel_state_leaf_input = ChannelStateLeafInput()
        elif mapping_value and mapping_value.casefold() == "customField".casefold():
            from .custom_field_leaf_input import CustomFieldLeafInput

            result.custom_field_leaf_input = CustomFieldLeafInput()
        elif mapping_value and mapping_value.casefold() == "engagementTracking".casefold():
            from .engagement_tracking_leaf_input import EngagementTrackingLeafInput

            result.engagement_tracking_leaf_input = EngagementTrackingLeafInput()
        elif mapping_value and mapping_value.casefold() == "event".casefold():
            from .event_leaf_input import EventLeafInput

            result.event_leaf_input = EventLeafInput()
        elif mapping_value and mapping_value.casefold() == "order".casefold():
            from .order_leaf_input import OrderLeafInput

            result.order_leaf_input = OrderLeafInput()
        elif mapping_value and mapping_value.casefold() == "stepMessage".casefold():
            from .step_message_leaf_input import StepMessageLeafInput

            result.step_message_leaf_input = StepMessageLeafInput()
        elif mapping_value and mapping_value.casefold() == "tag".casefold():
            from .tag_leaf_input import TagLeafInput

            result.tag_leaf_input = TagLeafInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .attribute_leaf_input import AttributeLeafInput
        from .birthday_leaf_input import BirthdayLeafInput
        from .branch_condition_input import BranchConditionInput
        from .branch_property_leaf_input import BranchPropertyLeafInput
        from .channel_state_leaf_input import ChannelStateLeafInput
        from .custom_field_leaf_input import CustomFieldLeafInput
        from .engagement_tracking_leaf_input import EngagementTrackingLeafInput
        from .event_leaf_input import EventLeafInput
        from .order_leaf_input import OrderLeafInput
        from .step_message_leaf_input import StepMessageLeafInput
        from .tag_leaf_input import TagLeafInput

        if self.attribute_leaf_input:
            return self.attribute_leaf_input.get_field_deserializers()
        if self.birthday_leaf_input:
            return self.birthday_leaf_input.get_field_deserializers()
        if self.branch_condition_input:
            return self.branch_condition_input.get_field_deserializers()
        if self.branch_property_leaf_input:
            return self.branch_property_leaf_input.get_field_deserializers()
        if self.channel_state_leaf_input:
            return self.channel_state_leaf_input.get_field_deserializers()
        if self.custom_field_leaf_input:
            return self.custom_field_leaf_input.get_field_deserializers()
        if self.engagement_tracking_leaf_input:
            return self.engagement_tracking_leaf_input.get_field_deserializers()
        if self.event_leaf_input:
            return self.event_leaf_input.get_field_deserializers()
        if self.order_leaf_input:
            return self.order_leaf_input.get_field_deserializers()
        if self.step_message_leaf_input:
            return self.step_message_leaf_input.get_field_deserializers()
        if self.tag_leaf_input:
            return self.tag_leaf_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.attribute_leaf_input is not None:
            writer.write_object_value(None, self.attribute_leaf_input)
        elif self.birthday_leaf_input is not None:
            writer.write_object_value(None, self.birthday_leaf_input)
        elif self.branch_condition_input is not None:
            writer.write_object_value(None, self.branch_condition_input)
        elif self.branch_property_leaf_input is not None:
            writer.write_object_value(None, self.branch_property_leaf_input)
        elif self.channel_state_leaf_input is not None:
            writer.write_object_value(None, self.channel_state_leaf_input)
        elif self.custom_field_leaf_input is not None:
            writer.write_object_value(None, self.custom_field_leaf_input)
        elif self.engagement_tracking_leaf_input is not None:
            writer.write_object_value(None, self.engagement_tracking_leaf_input)
        elif self.event_leaf_input is not None:
            writer.write_object_value(None, self.event_leaf_input)
        elif self.order_leaf_input is not None:
            writer.write_object_value(None, self.order_leaf_input)
        elif self.step_message_leaf_input is not None:
            writer.write_object_value(None, self.step_message_leaf_input)
        elif self.tag_leaf_input is not None:
            writer.write_object_value(None, self.tag_leaf_input)
    

