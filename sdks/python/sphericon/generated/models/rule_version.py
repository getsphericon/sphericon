from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .rule_action import RuleAction
    from .rule_condition import RuleCondition
    from .rule_trigger_event import RuleTriggerEvent

@dataclass
class RuleVersion(AdditionalDataHolder, BackedModel, Parsable):
    """
    One version of a Rule's definition (ADR 0065): its Trigger events, Condition and Actions
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Rule's ordered Actions
    actions: Optional[list[RuleAction]] = None
    # The Contact must match this condition for the Rule to fire; an empty group matches every Contact
    condition: Optional[RuleCondition] = None
    # 1 for the first version, plus one per version after it
    number: Optional[int] = None
    # The Event actions that make the Rule fire; any one of them does
    trigger_events: Optional[list[RuleTriggerEvent]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RuleVersion:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RuleVersion
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RuleVersion()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .rule_action import RuleAction
        from .rule_condition import RuleCondition
        from .rule_trigger_event import RuleTriggerEvent

        from .rule_action import RuleAction
        from .rule_condition import RuleCondition
        from .rule_trigger_event import RuleTriggerEvent

        fields: dict[str, Callable[[Any], None]] = {
            "actions": lambda n : setattr(self, 'actions', n.get_collection_of_object_values(RuleAction)),
            "condition": lambda n : setattr(self, 'condition', n.get_object_value(RuleCondition)),
            "number": lambda n : setattr(self, 'number', n.get_int_value()),
            "triggerEvents": lambda n : setattr(self, 'trigger_events', n.get_collection_of_object_values(RuleTriggerEvent)),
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
        writer.write_collection_of_object_values("actions", self.actions)
        writer.write_object_value("condition", self.condition)
        writer.write_int_value("number", self.number)
        writer.write_collection_of_object_values("triggerEvents", self.trigger_events)
        writer.write_additional_data_value(self.additional_data)
    

