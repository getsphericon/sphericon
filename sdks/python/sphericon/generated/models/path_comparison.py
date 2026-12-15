from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .compared_figure import ComparedFigure
    from .compared_path import ComparedPath
    from .comparison_direction import ComparisonDirection
    from .comparison_status import ComparisonStatus

@dataclass
class PathComparison(AdditionalDataHolder, BackedModel, Parsable):
    """
    A path of a Split against the first on one figure
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The first path of the Split
    control: Optional[ComparedPath] = None
    # The path's value minus the control's, given while collecting too
    difference: Optional[float] = None
    # Whether the path is better or worse than the control; present only when `status` is `significant`
    direction: Optional[ComparisonDirection] = None
    # What a figure of a Split's comparison is: the share of counted enrollments whose contact recordedthe goal action within the Conversion window, the share of tracked messages clicked, or therevenue per tracked message
    figure: Optional[ComparedFigure] = None
    # The lower bound of the true difference at 95% shared over the Split's comparisons; absent while the interval has no width to give (a side with under two samples, or no variance at all)
    lower: Optional[float] = None
    # The path compared with it
    path: Optional[ComparedPath] = None
    # What a comparison says: `collecting` until each side holds 100 counted samples and 10successes, then `significant` when its interval at 95% (shared over every comparison of the Split)excludes zero, else `not_significant`. The reading stays valid however often it is read.
    status: Optional[ComparisonStatus] = None
    # The upper bound of the true difference, absent as `lower` is
    upper: Optional[float] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> PathComparison:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: PathComparison
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return PathComparison()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .compared_figure import ComparedFigure
        from .compared_path import ComparedPath
        from .comparison_direction import ComparisonDirection
        from .comparison_status import ComparisonStatus

        from .compared_figure import ComparedFigure
        from .compared_path import ComparedPath
        from .comparison_direction import ComparisonDirection
        from .comparison_status import ComparisonStatus

        fields: dict[str, Callable[[Any], None]] = {
            "control": lambda n : setattr(self, 'control', n.get_object_value(ComparedPath)),
            "difference": lambda n : setattr(self, 'difference', n.get_float_value()),
            "direction": lambda n : setattr(self, 'direction', n.get_enum_value(ComparisonDirection)),
            "figure": lambda n : setattr(self, 'figure', n.get_enum_value(ComparedFigure)),
            "lower": lambda n : setattr(self, 'lower', n.get_float_value()),
            "path": lambda n : setattr(self, 'path', n.get_object_value(ComparedPath)),
            "status": lambda n : setattr(self, 'status', n.get_enum_value(ComparisonStatus)),
            "upper": lambda n : setattr(self, 'upper', n.get_float_value()),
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
        writer.write_object_value("control", self.control)
        writer.write_float_value("difference", self.difference)
        writer.write_enum_value("direction", self.direction)
        writer.write_enum_value("figure", self.figure)
        writer.write_float_value("lower", self.lower)
        writer.write_object_value("path", self.path)
        writer.write_enum_value("status", self.status)
        writer.write_float_value("upper", self.upper)
        writer.write_additional_data_value(self.additional_data)
    

