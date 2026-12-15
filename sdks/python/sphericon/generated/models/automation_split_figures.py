from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .absent_figure import AbsentFigure
    from .automation_split_path_figures import AutomationSplitPathFigures
    from .path_comparison import PathComparison

@dataclass
class AutomationSplitFigures(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Split of one version, its paths compared with the first (ADR 0192). The figures are those ofthat version's enrollments alone
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The figures not given, each with its reason
    absent: Optional[list[AbsentFigure]] = None
    # Each path other than the first against it, on every figure given
    comparisons: Optional[list[PathComparison]] = None
    # How long after an enrollment passes the Split its goal still counts for its path, in days
    conversion_window_days: Optional[int] = None
    # The Split's paths in order, the control first
    paths: Optional[list[AutomationSplitPathFigures]] = None
    # The Split's Step id, the same in every version
    step_id: Optional[UUID] = None
    # The version's number
    version: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationSplitFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationSplitFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationSplitFigures()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .absent_figure import AbsentFigure
        from .automation_split_path_figures import AutomationSplitPathFigures
        from .path_comparison import PathComparison

        from .absent_figure import AbsentFigure
        from .automation_split_path_figures import AutomationSplitPathFigures
        from .path_comparison import PathComparison

        fields: dict[str, Callable[[Any], None]] = {
            "absent": lambda n : setattr(self, 'absent', n.get_collection_of_object_values(AbsentFigure)),
            "comparisons": lambda n : setattr(self, 'comparisons', n.get_collection_of_object_values(PathComparison)),
            "conversionWindowDays": lambda n : setattr(self, 'conversion_window_days', n.get_int_value()),
            "paths": lambda n : setattr(self, 'paths', n.get_collection_of_object_values(AutomationSplitPathFigures)),
            "stepId": lambda n : setattr(self, 'step_id', n.get_uuid_value()),
            "version": lambda n : setattr(self, 'version', n.get_int_value()),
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
        writer.write_collection_of_object_values("absent", self.absent)
        writer.write_collection_of_object_values("comparisons", self.comparisons)
        writer.write_int_value("conversionWindowDays", self.conversion_window_days)
        writer.write_collection_of_object_values("paths", self.paths)
        writer.write_uuid_value("stepId", self.step_id)
        writer.write_int_value("version", self.version)
        writer.write_additional_data_value(self.additional_data)
    

