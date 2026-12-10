from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .engagement_tracking_consent import EngagementTrackingConsent
    from .engagement_tracking_outcome import EngagementTrackingOutcome

@dataclass
class RecordedEngagementTrackingConsent(AdditionalDataHolder, BackedModel, Parsable):
    """
    The answer to recording an Engagement tracking consent: what became of the observation and the consent that stands after it, with the id the consent is read by
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Destination's consent after the observation
    consent: Optional[EngagementTrackingConsent] = None
    # The id of the consent that stands, read at the `Location` of the answer
    id: Optional[str] = None
    # Whether the observation set the consent
    outcome: Optional[EngagementTrackingOutcome] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RecordedEngagementTrackingConsent:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RecordedEngagementTrackingConsent
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RecordedEngagementTrackingConsent()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .engagement_tracking_consent import EngagementTrackingConsent
        from .engagement_tracking_outcome import EngagementTrackingOutcome

        from .engagement_tracking_consent import EngagementTrackingConsent
        from .engagement_tracking_outcome import EngagementTrackingOutcome

        fields: dict[str, Callable[[Any], None]] = {
            "consent": lambda n : setattr(self, 'consent', n.get_object_value(EngagementTrackingConsent)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "outcome": lambda n : setattr(self, 'outcome', n.get_enum_value(EngagementTrackingOutcome)),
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
        writer.write_object_value("consent", self.consent)
        writer.write_str_value("id", self.id)
        writer.write_enum_value("outcome", self.outcome)
        writer.write_additional_data_value(self.additional_data)
    

