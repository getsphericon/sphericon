from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .split_path import SplitPath
    from .split_step_type import SplitStep_type

@dataclass
class SplitStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step that sends each Enrollment down one of its paths by weight (ADR 0124): a hash of theContact, the Split and the Enrollment's ordinal chooses the path, so the same Enrollment alwaystakes the same path and a new Enrollment of the Contact draws again. In an Automation with ayearly date Trigger the anniversary year takes the ordinal's place, so the Contact draws againeach year (ADR 0126). An empty path is a holdout. The paths rejoin at the Step after the Split.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # How long after an Enrollment passes the Split its goal still counts for the Split's path, indays (ADR 0192)
    conversion_window_days: Optional[int] = None
    # The Step's id
    id: Optional[UUID] = None
    # The paths, in order. The first is the control every other path is compared with.
    paths: Optional[list[SplitPath]] = None
    # The type property
    type: Optional[SplitStep_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SplitStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SplitStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SplitStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .split_path import SplitPath
        from .split_step_type import SplitStep_type

        from .split_path import SplitPath
        from .split_step_type import SplitStep_type

        fields: dict[str, Callable[[Any], None]] = {
            "conversionWindowDays": lambda n : setattr(self, 'conversion_window_days', n.get_int_value()),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "paths": lambda n : setattr(self, 'paths', n.get_collection_of_object_values(SplitPath)),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(SplitStep_type)),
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
        writer.write_additional_data_value(self.additional_data)
    

