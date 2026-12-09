from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .rule_action_result import RuleActionResult

@dataclass
class RuleFiringResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    One execution of a Rule for one Event, with what each Action did. Erased with the Contact.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Trigger event: the action of the Event that fired the Rule
    action: Optional[str] = None
    # When the last Action finished; absent while Actions are still to run
    completed_at: Optional[datetime.datetime] = None
    # The Contact the Event was for
    contact_id: Optional[str] = None
    # When the Rule fired
    created_at: Optional[datetime.datetime] = None
    # The Event's source id: the same Event delivered twice fires a Rule once
    event_source_id: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # One result per Action run so far, in the Rule's order
    results: Optional[list[RuleActionResult]] = None
    # The Rule that fired
    rule_id: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RuleFiringResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RuleFiringResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RuleFiringResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .rule_action_result import RuleActionResult

        from .rule_action_result import RuleActionResult

        fields: dict[str, Callable[[Any], None]] = {
            "action": lambda n : setattr(self, 'action', n.get_str_value()),
            "completedAt": lambda n : setattr(self, 'completed_at', n.get_datetime_value()),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "eventSourceId": lambda n : setattr(self, 'event_source_id', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "results": lambda n : setattr(self, 'results', n.get_collection_of_object_values(RuleActionResult)),
            "ruleId": lambda n : setattr(self, 'rule_id', n.get_str_value()),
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
        writer.write_str_value("action", self.action)
        writer.write_datetime_value("completedAt", self.completed_at)
        writer.write_str_value("contactId", self.contact_id)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("eventSourceId", self.event_source_id)
        writer.write_str_value("id", self.id)
        writer.write_collection_of_object_values("results", self.results)
        writer.write_str_value("ruleId", self.rule_id)
        writer.write_additional_data_value(self.additional_data)
    

