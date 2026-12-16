from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .lint_finding import LintFinding
    from .review_warning_code import ReviewWarningCode
    from .review_warning_figures import ReviewWarningFigures

@dataclass
class ReviewWarning(AdditionalDataHolder, BackedModel, Parsable):
    """
    One thing a review warns of (ADR 0272). A warning never blocks a schedule or a send.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # What the warning is
    code: Optional[ReviewWarningCode] = None
    # The figures behind the warning
    figures: Optional[ReviewWarningFigures] = None
    # The lint finding behind a `content` warning
    finding: Optional[LintFinding] = None
    # What to know, in the server's words
    message: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ReviewWarning:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ReviewWarning
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ReviewWarning()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .lint_finding import LintFinding
        from .review_warning_code import ReviewWarningCode
        from .review_warning_figures import ReviewWarningFigures

        from .lint_finding import LintFinding
        from .review_warning_code import ReviewWarningCode
        from .review_warning_figures import ReviewWarningFigures

        fields: dict[str, Callable[[Any], None]] = {
            "code": lambda n : setattr(self, 'code', n.get_enum_value(ReviewWarningCode)),
            "figures": lambda n : setattr(self, 'figures', n.get_object_value(ReviewWarningFigures)),
            "finding": lambda n : setattr(self, 'finding', n.get_object_value(LintFinding)),
            "message": lambda n : setattr(self, 'message', n.get_str_value()),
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
        writer.write_enum_value("code", self.code)
        writer.write_object_value("figures", self.figures)
        writer.write_object_value("finding", self.finding)
        writer.write_str_value("message", self.message)
        writer.write_additional_data_value(self.additional_data)
    

