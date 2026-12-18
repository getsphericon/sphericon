from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .consent_history_entry_lifted_refusal_member1 import ConsentHistoryEntry_liftedRefusalMember1

@dataclass
class ConsentHistoryEntry_liftedRefusal(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes bool, ConsentHistoryEntry_liftedRefusalMember1
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type bool
    boolean: Optional[bool] = None
    # Composed type representation for type ConsentHistoryEntry_liftedRefusalMember1
    consent_history_entry_lifted_refusal_member1: Optional[ConsentHistoryEntry_liftedRefusalMember1] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConsentHistoryEntry_liftedRefusal:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConsentHistoryEntry_liftedRefusal
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = ConsentHistoryEntry_liftedRefusal()
        if boolean_value := parse_node.get_bool_value():
            result.boolean = boolean_value
        else:
            from .consent_history_entry_lifted_refusal_member1 import ConsentHistoryEntry_liftedRefusalMember1

            result.consent_history_entry_lifted_refusal_member1 = ConsentHistoryEntry_liftedRefusalMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .consent_history_entry_lifted_refusal_member1 import ConsentHistoryEntry_liftedRefusalMember1

        if self.consent_history_entry_lifted_refusal_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.consent_history_entry_lifted_refusal_member1)
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.boolean:
            writer.write_bool_value(None, self.boolean)
        else:
            writer.write_object_value(None, self.consent_history_entry_lifted_refusal_member1)
    

