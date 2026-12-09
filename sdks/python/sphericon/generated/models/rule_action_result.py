from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .rule_action_status import RuleActionStatus
    from .rule_action_type import RuleActionType

@dataclass
class RuleActionResult(AdditionalDataHolder, BackedModel, Parsable):
    """
    What one Action did when a Rule fired
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Why it failed or was skipped
    detail: Optional[str] = None
    # How it ended; a skipped Action is an expected outcome, not an error
    status: Optional[RuleActionStatus] = None
    # The Action's kind
    type: Optional[RuleActionType] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RuleActionResult:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RuleActionResult
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RuleActionResult()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .rule_action_status import RuleActionStatus
        from .rule_action_type import RuleActionType

        from .rule_action_status import RuleActionStatus
        from .rule_action_type import RuleActionType

        fields: dict[str, Callable[[Any], None]] = {
            "detail": lambda n : setattr(self, 'detail', n.get_str_value()),
            "status": lambda n : setattr(self, 'status', n.get_enum_value(RuleActionStatus)),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(RuleActionType)),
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
        writer.write_str_value("detail", self.detail)
        writer.write_enum_value("status", self.status)
        writer.write_enum_value("type", self.type)
        writer.write_additional_data_value(self.additional_data)
    

