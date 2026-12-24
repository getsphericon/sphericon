from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .confirmation_provenance import ConfirmationProvenance
    from .consent_history_entry_brand import ConsentHistoryEntry_brand
    from .consent_history_entry_lifted_refusal import ConsentHistoryEntry_liftedRefusal
    from .consent_history_entry_source import ConsentHistoryEntry_source
    from .consent_history_entry_wording import ConsentHistoryEntry_wording
    from .consent_history_kind import ConsentHistoryKind
    from .consent_return_via import ConsentReturnVia
    from .engagement_tracking_provenance import EngagementTrackingProvenance
    from .opt_out_message import OptOutMessage
    from .opt_out_via import OptOutVia
    from .sending_source import SendingSource
    from .suppression_reason import SuppressionReason

@dataclass
class ConsentHistoryEntry(AdditionalDataHolder, BackedModel, Parsable):
    """
    One fact of a Destination's Consent history, at the time it occurred. The fields beside the kind are set on the kinds they describe and null on the rest
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The brand a Confirmation's evidence names, as an import or the API brought it; null without one
    brand: Optional[ConsentHistoryEntry_brand] = None
    # Whether a Confirmation, a return or a grant was recorded through a link of a Captured message, so it counts only for sends that a Test inbox captures; false on every other fact
    captured: Optional[bool] = None
    # An observation that occurred before the standing state and so changed nothing (ADR 0154): recorded at its own time, with no effect
    changed_nothing: Optional[bool] = None
    # What the fact is
    kind: Optional[ConsentHistoryKind] = None
    # Whether the keyword Confirmation also lifted an SMS opt-out; null if the proof does not say
    lifted_refusal: Optional[ConsentHistoryEntry_liftedRefusal] = None
    # The message whose link or button an opt-out used; null when it names none
    message: Optional[OptOutMessage] = None
    # When it occurred
    occurred_at: Optional[datetime.datetime] = None
    # How a Confirmation was obtained; null on every other kind
    provenance: Optional[ConfirmationProvenance] = None
    # How the opt-out was lifted, if the Event records a return origin
    return_via: Optional[ConsentReturnVia] = None
    # The Sending source of an opt-out or a return; null on every other kind, and on an email observation that changed nothing, which does not say which
    sending_source: Optional[SendingSource] = None
    # Where a Confirmation's consent was collected, as an import or the API brought it; null without one
    source: Optional[ConsentHistoryEntry_source] = None
    # Why a Destination was suppressed, on a Suppression made or lifted; null on every other kind
    suppression_reason: Optional[SuppressionReason] = None
    # Who recorded an Engagement tracking consent; null on every other kind
    tracking_provenance: Optional[EngagementTrackingProvenance] = None
    # How the person stopped, on an opt-out; on a return `api` where the customer's server lifted the opt-out (ADR 0270). Null on every other kind and where the Event does not say
    via: Optional[OptOutVia] = None
    # The consent wording a Confirmation's evidence carries, as an import or the API brought it; null without one
    wording: Optional[ConsentHistoryEntry_wording] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConsentHistoryEntry:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConsentHistoryEntry
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ConsentHistoryEntry()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .confirmation_provenance import ConfirmationProvenance
        from .consent_history_entry_brand import ConsentHistoryEntry_brand
        from .consent_history_entry_lifted_refusal import ConsentHistoryEntry_liftedRefusal
        from .consent_history_entry_source import ConsentHistoryEntry_source
        from .consent_history_entry_wording import ConsentHistoryEntry_wording
        from .consent_history_kind import ConsentHistoryKind
        from .consent_return_via import ConsentReturnVia
        from .engagement_tracking_provenance import EngagementTrackingProvenance
        from .opt_out_message import OptOutMessage
        from .opt_out_via import OptOutVia
        from .sending_source import SendingSource
        from .suppression_reason import SuppressionReason

        from .confirmation_provenance import ConfirmationProvenance
        from .consent_history_entry_brand import ConsentHistoryEntry_brand
        from .consent_history_entry_lifted_refusal import ConsentHistoryEntry_liftedRefusal
        from .consent_history_entry_source import ConsentHistoryEntry_source
        from .consent_history_entry_wording import ConsentHistoryEntry_wording
        from .consent_history_kind import ConsentHistoryKind
        from .consent_return_via import ConsentReturnVia
        from .engagement_tracking_provenance import EngagementTrackingProvenance
        from .opt_out_message import OptOutMessage
        from .opt_out_via import OptOutVia
        from .sending_source import SendingSource
        from .suppression_reason import SuppressionReason

        fields: dict[str, Callable[[Any], None]] = {
            "brand": lambda n : setattr(self, 'brand', n.get_object_value(ConsentHistoryEntry_brand)),
            "captured": lambda n : setattr(self, 'captured', n.get_bool_value()),
            "changedNothing": lambda n : setattr(self, 'changed_nothing', n.get_bool_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(ConsentHistoryKind)),
            "liftedRefusal": lambda n : setattr(self, 'lifted_refusal', n.get_object_value(ConsentHistoryEntry_liftedRefusal)),
            "message": lambda n : setattr(self, 'message', n.get_object_value(OptOutMessage)),
            "occurredAt": lambda n : setattr(self, 'occurred_at', n.get_datetime_value()),
            "provenance": lambda n : setattr(self, 'provenance', n.get_enum_value(ConfirmationProvenance)),
            "returnVia": lambda n : setattr(self, 'return_via', n.get_enum_value(ConsentReturnVia)),
            "sendingSource": lambda n : setattr(self, 'sending_source', n.get_object_value(SendingSource)),
            "source": lambda n : setattr(self, 'source', n.get_object_value(ConsentHistoryEntry_source)),
            "suppressionReason": lambda n : setattr(self, 'suppression_reason', n.get_enum_value(SuppressionReason)),
            "trackingProvenance": lambda n : setattr(self, 'tracking_provenance', n.get_enum_value(EngagementTrackingProvenance)),
            "via": lambda n : setattr(self, 'via', n.get_enum_value(OptOutVia)),
            "wording": lambda n : setattr(self, 'wording', n.get_object_value(ConsentHistoryEntry_wording)),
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
        writer.write_object_value("brand", self.brand)
        writer.write_bool_value("captured", self.captured)
        writer.write_bool_value("changedNothing", self.changed_nothing)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("liftedRefusal", self.lifted_refusal)
        writer.write_object_value("message", self.message)
        writer.write_datetime_value("occurredAt", self.occurred_at)
        writer.write_enum_value("provenance", self.provenance)
        writer.write_enum_value("returnVia", self.return_via)
        writer.write_object_value("sendingSource", self.sending_source)
        writer.write_object_value("source", self.source)
        writer.write_enum_value("suppressionReason", self.suppression_reason)
        writer.write_enum_value("trackingProvenance", self.tracking_provenance)
        writer.write_enum_value("via", self.via)
        writer.write_object_value("wording", self.wording)
        writer.write_additional_data_value(self.additional_data)
    

