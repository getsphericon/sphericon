from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .rule_dry_run_action import RuleDryRunAction
    from .rule_dry_run_outcome import RuleDryRunOutcome

@dataclass
class RuleDryRunResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    What a stored Event would do to a Rule. Nothing was written or run.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Actions that would run, in order; empty unless the Rule would fire
    actions: Optional[list[RuleDryRunAction]] = None
    # Whether the Rule would fire and, if not, why
    outcome: Optional[RuleDryRunOutcome] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RuleDryRunResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RuleDryRunResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RuleDryRunResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .rule_dry_run_action import RuleDryRunAction
        from .rule_dry_run_outcome import RuleDryRunOutcome

        from .rule_dry_run_action import RuleDryRunAction
        from .rule_dry_run_outcome import RuleDryRunOutcome

        fields: dict[str, Callable[[Any], None]] = {
            "actions": lambda n : setattr(self, 'actions', n.get_collection_of_object_values(RuleDryRunAction)),
            "outcome": lambda n : setattr(self, 'outcome', n.get_enum_value(RuleDryRunOutcome)),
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
        writer.write_enum_value("outcome", self.outcome)
        writer.write_additional_data_value(self.additional_data)
    

