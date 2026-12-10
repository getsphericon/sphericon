from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .control_group_comparison_lower import ControlGroupComparison_lower
    from .control_group_comparison_upper import ControlGroupComparison_upper

@dataclass
class ControlGroupComparison(AdditionalDataHolder, BackedModel, Parsable):
    """
    One figure of a Control group period, for the Control group and for the rest of the Contacts:the difference is the rest's minus the Control group's, which is what the marketing adds, withits 95% confidence interval
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The figure over the Contacts of the Control group
    control_group: Optional[float] = None
    # `rest` minus `controlGroup`
    difference: Optional[float] = None
    # The lower end of the difference's 95% confidence interval; null while either group has fewerthan two Contacts
    lower: Optional[ControlGroupComparison_lower] = None
    # The figure over every other Contact
    rest: Optional[float] = None
    # The upper end of the difference's 95% confidence interval; null while either group has fewerthan two Contacts
    upper: Optional[ControlGroupComparison_upper] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ControlGroupComparison:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ControlGroupComparison
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ControlGroupComparison()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .control_group_comparison_lower import ControlGroupComparison_lower
        from .control_group_comparison_upper import ControlGroupComparison_upper

        from .control_group_comparison_lower import ControlGroupComparison_lower
        from .control_group_comparison_upper import ControlGroupComparison_upper

        fields: dict[str, Callable[[Any], None]] = {
            "controlGroup": lambda n : setattr(self, 'control_group', n.get_float_value()),
            "difference": lambda n : setattr(self, 'difference', n.get_float_value()),
            "lower": lambda n : setattr(self, 'lower', n.get_object_value(ControlGroupComparison_lower)),
            "rest": lambda n : setattr(self, 'rest', n.get_float_value()),
            "upper": lambda n : setattr(self, 'upper', n.get_object_value(ControlGroupComparison_upper)),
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
        writer.write_float_value("controlGroup", self.control_group)
        writer.write_float_value("difference", self.difference)
        writer.write_object_value("lower", self.lower)
        writer.write_float_value("rest", self.rest)
        writer.write_object_value("upper", self.upper)
        writer.write_additional_data_value(self.additional_data)
    

