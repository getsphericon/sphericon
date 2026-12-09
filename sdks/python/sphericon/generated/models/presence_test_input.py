from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .presence_operator import PresenceOperator
    from .presence_test_input_kind import PresenceTestInput_kind

@dataclass
class PresenceTestInput(BackedModel, Parsable):
    """
    A test of whether a value is set at all
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The kind property
    kind: Optional[PresenceTestInput_kind] = None
    # Set or not set
    operator: Optional[PresenceOperator] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> PresenceTestInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: PresenceTestInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return PresenceTestInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .presence_operator import PresenceOperator
        from .presence_test_input_kind import PresenceTestInput_kind

        from .presence_operator import PresenceOperator
        from .presence_test_input_kind import PresenceTestInput_kind

        fields: dict[str, Callable[[Any], None]] = {
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(PresenceTestInput_kind)),
            "operator": lambda n : setattr(self, 'operator', n.get_enum_value(PresenceOperator)),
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
        writer.write_enum_value("kind", self.kind)
        writer.write_enum_value("operator", self.operator)
    

