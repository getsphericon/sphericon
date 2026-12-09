from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .rule_action_input import RuleActionInput
    from .rule_condition_input import RuleConditionInput

@dataclass
class UpdateRuleInput(BackedModel, Parsable):
    """
    Request body for updating a Rule. The name is the Rule's own; the Trigger events, condition and Actions write the draft, and the ones left out keep the draft's, else the live version's.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Actions to run, in order
    actions: Optional[list[RuleActionInput]] = None
    # A Rule's Condition: the tree of tests the Contact and the Event that fired the Rule match
    condition: Optional[RuleConditionInput] = None
    # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (422).
    name: Optional[str] = None
    # The rule's `revision` the edit was made on (ADR 0119): the one it was read with
    revision: Optional[int] = None
    # The Event actions that make the Rule fire; at least one
    trigger_events: Optional[list[str]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpdateRuleInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpdateRuleInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return UpdateRuleInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .rule_action_input import RuleActionInput
        from .rule_condition_input import RuleConditionInput

        from .rule_action_input import RuleActionInput
        from .rule_condition_input import RuleConditionInput

        fields: dict[str, Callable[[Any], None]] = {
            "actions": lambda n : setattr(self, 'actions', n.get_collection_of_object_values(RuleActionInput)),
            "condition": lambda n : setattr(self, 'condition', n.get_object_value(RuleConditionInput)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "triggerEvents": lambda n : setattr(self, 'trigger_events', n.get_collection_of_primitive_values(str)),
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
        writer.write_str_value("name", self.name)
        writer.write_int_value("revision", self.revision)
        writer.write_collection_of_primitive_values("triggerEvents", self.trigger_events)
    

