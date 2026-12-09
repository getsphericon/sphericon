from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .split_path_step_input import SplitPathStepInput

@dataclass
class SplitPathInput(BackedModel, Parsable):
    """
    A path of a Split, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The path's id; omitted, the path is given one
    id: Optional[UUID] = None
    # The path's Steps, in order; none is a holdout, sent nothing, that goes on to the Step afterthe Split
    steps: Optional[list[SplitPathStepInput]] = None
    # The path's share of the Contacts that reach the Split, a whole percentage. The weights of aSplit's paths sum to 100, or the save is refused, naming the Split.
    weight: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SplitPathInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SplitPathInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SplitPathInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .split_path_step_input import SplitPathStepInput

        from .split_path_step_input import SplitPathStepInput

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "steps": lambda n : setattr(self, 'steps', n.get_collection_of_object_values(SplitPathStepInput)),
            "weight": lambda n : setattr(self, 'weight', n.get_int_value()),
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
        writer.write_uuid_value("id", self.id)
        writer.write_collection_of_object_values("steps", self.steps)
        writer.write_int_value("weight", self.weight)
    

