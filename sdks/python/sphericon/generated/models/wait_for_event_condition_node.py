from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .attribute_leaf import AttributeLeaf
    from .birthday_leaf import BirthdayLeaf
    from .channel_state_leaf import ChannelStateLeaf
    from .custom_field_leaf import CustomFieldLeaf
    from .engagement_tracking_leaf import EngagementTrackingLeaf
    from .event_leaf import EventLeaf
    from .order_leaf import OrderLeaf
    from .tag_leaf import TagLeaf
    from .wait_for_event_condition import WaitForEventCondition
    from .wait_for_event_property_leaf import WaitForEventPropertyLeaf

@dataclass
class WaitForEventConditionNode(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes AttributeLeaf, BirthdayLeaf, ChannelStateLeaf, CustomFieldLeaf, EngagementTrackingLeaf, EventLeaf, OrderLeaf, TagLeaf, WaitForEventCondition, WaitForEventPropertyLeaf
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type AttributeLeaf
    attribute_leaf: Optional[AttributeLeaf] = None
    # Composed type representation for type BirthdayLeaf
    birthday_leaf: Optional[BirthdayLeaf] = None
    # Composed type representation for type ChannelStateLeaf
    channel_state_leaf: Optional[ChannelStateLeaf] = None
    # Composed type representation for type CustomFieldLeaf
    custom_field_leaf: Optional[CustomFieldLeaf] = None
    # Composed type representation for type EngagementTrackingLeaf
    engagement_tracking_leaf: Optional[EngagementTrackingLeaf] = None
    # Composed type representation for type EventLeaf
    event_leaf: Optional[EventLeaf] = None
    # Composed type representation for type OrderLeaf
    order_leaf: Optional[OrderLeaf] = None
    # Composed type representation for type TagLeaf
    tag_leaf: Optional[TagLeaf] = None
    # Composed type representation for type WaitForEventCondition
    wait_for_event_condition: Optional[WaitForEventCondition] = None
    # Composed type representation for type WaitForEventPropertyLeaf
    wait_for_event_property_leaf: Optional[WaitForEventPropertyLeaf] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitForEventConditionNode:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitForEventConditionNode
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = WaitForEventConditionNode()
        if mapping_value and mapping_value.casefold() == "attribute".casefold():
            from .attribute_leaf import AttributeLeaf

            result.attribute_leaf = AttributeLeaf()
        elif mapping_value and mapping_value.casefold() == "birthday".casefold():
            from .birthday_leaf import BirthdayLeaf

            result.birthday_leaf = BirthdayLeaf()
        elif mapping_value and mapping_value.casefold() == "channelState".casefold():
            from .channel_state_leaf import ChannelStateLeaf

            result.channel_state_leaf = ChannelStateLeaf()
        elif mapping_value and mapping_value.casefold() == "customField".casefold():
            from .custom_field_leaf import CustomFieldLeaf

            result.custom_field_leaf = CustomFieldLeaf()
        elif mapping_value and mapping_value.casefold() == "engagementTracking".casefold():
            from .engagement_tracking_leaf import EngagementTrackingLeaf

            result.engagement_tracking_leaf = EngagementTrackingLeaf()
        elif mapping_value and mapping_value.casefold() == "event".casefold():
            from .event_leaf import EventLeaf

            result.event_leaf = EventLeaf()
        elif mapping_value and mapping_value.casefold() == "order".casefold():
            from .order_leaf import OrderLeaf

            result.order_leaf = OrderLeaf()
        elif mapping_value and mapping_value.casefold() == "tag".casefold():
            from .tag_leaf import TagLeaf

            result.tag_leaf = TagLeaf()
        elif mapping_value and mapping_value.casefold() == "group".casefold():
            from .wait_for_event_condition import WaitForEventCondition

            result.wait_for_event_condition = WaitForEventCondition()
        elif mapping_value and mapping_value.casefold() == "property".casefold():
            from .wait_for_event_property_leaf import WaitForEventPropertyLeaf

            result.wait_for_event_property_leaf = WaitForEventPropertyLeaf()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .attribute_leaf import AttributeLeaf
        from .birthday_leaf import BirthdayLeaf
        from .channel_state_leaf import ChannelStateLeaf
        from .custom_field_leaf import CustomFieldLeaf
        from .engagement_tracking_leaf import EngagementTrackingLeaf
        from .event_leaf import EventLeaf
        from .order_leaf import OrderLeaf
        from .tag_leaf import TagLeaf
        from .wait_for_event_condition import WaitForEventCondition
        from .wait_for_event_property_leaf import WaitForEventPropertyLeaf

        if self.attribute_leaf:
            return self.attribute_leaf.get_field_deserializers()
        if self.birthday_leaf:
            return self.birthday_leaf.get_field_deserializers()
        if self.channel_state_leaf:
            return self.channel_state_leaf.get_field_deserializers()
        if self.custom_field_leaf:
            return self.custom_field_leaf.get_field_deserializers()
        if self.engagement_tracking_leaf:
            return self.engagement_tracking_leaf.get_field_deserializers()
        if self.event_leaf:
            return self.event_leaf.get_field_deserializers()
        if self.order_leaf:
            return self.order_leaf.get_field_deserializers()
        if self.tag_leaf:
            return self.tag_leaf.get_field_deserializers()
        if self.wait_for_event_condition:
            return self.wait_for_event_condition.get_field_deserializers()
        if self.wait_for_event_property_leaf:
            return self.wait_for_event_property_leaf.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.attribute_leaf is not None:
            writer.write_object_value(None, self.attribute_leaf)
        elif self.birthday_leaf is not None:
            writer.write_object_value(None, self.birthday_leaf)
        elif self.channel_state_leaf is not None:
            writer.write_object_value(None, self.channel_state_leaf)
        elif self.custom_field_leaf is not None:
            writer.write_object_value(None, self.custom_field_leaf)
        elif self.engagement_tracking_leaf is not None:
            writer.write_object_value(None, self.engagement_tracking_leaf)
        elif self.event_leaf is not None:
            writer.write_object_value(None, self.event_leaf)
        elif self.order_leaf is not None:
            writer.write_object_value(None, self.order_leaf)
        elif self.tag_leaf is not None:
            writer.write_object_value(None, self.tag_leaf)
        elif self.wait_for_event_condition is not None:
            writer.write_object_value(None, self.wait_for_event_condition)
        elif self.wait_for_event_property_leaf is not None:
            writer.write_object_value(None, self.wait_for_event_property_leaf)
    

