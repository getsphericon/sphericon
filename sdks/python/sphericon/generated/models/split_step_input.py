from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .split_path_input import SplitPathInput
    from .split_step_input_type import SplitStepInput_type

@dataclass
class SplitStepInput(BackedModel, Parsable):
    """
    A Split, as a request writes it. Its paths' weights sum to 100.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # How long after an Enrollment passes the Split its goal still counts for the Split's path, indays, 1 to 30 (ADR 0192). 7 when omitted.
    conversion_window_days: Optional[int] = 7
    # The Step's id; omitted, the Step is given one
    id: Optional[UUID] = None
    # The paths, in order: two to ten. The first is the control every other path is compared with.
    paths: Optional[list[SplitPathInput]] = None
    # The type property
    type: Optional[SplitStepInput_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SplitStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SplitStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SplitStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .split_path_input import SplitPathInput
        from .split_step_input_type import SplitStepInput_type

        from .split_path_input import SplitPathInput
        from .split_step_input_type import SplitStepInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "conversionWindowDays": lambda n : setattr(self, 'conversion_window_days', n.get_int_value()),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "paths": lambda n : setattr(self, 'paths', n.get_collection_of_object_values(SplitPathInput)),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(SplitStepInput_type)),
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
        writer.write_int_value("conversionWindowDays", self.conversion_window_days)
        writer.write_uuid_value("id", self.id)
        writer.write_collection_of_object_values("paths", self.paths)
        writer.write_enum_value("type", self.type)
    

