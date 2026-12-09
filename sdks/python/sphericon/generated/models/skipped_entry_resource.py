from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .skipped_entry_reason import SkippedEntryReason

@dataclass
class SkippedEntryResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    An entry of a contact into an automation that its entry checks refused. Erased with the contact,and never deleted for its age.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The automation the contact was not enrolled in
    automation_id: Optional[str] = None
    # The contact
    contact_id: Optional[str] = None
    # When the entry was skipped
    created_at: Optional[datetime.datetime] = None
    # The source id of the triggering Event (its dedupKey when it had one); absent when a rule'senroll action or a date Trigger's occurrence tried
    event_source_id: Optional[str] = None
    # The rule firing whose enroll action tried; absent when the automation's trigger did
    firing_id: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # When the enrollment would have begun: when its Event occurred, or the moment of the dateTrigger's occurrence
    occurred_at: Optional[datetime.datetime] = None
    # Why the entry was skipped
    reason: Optional[SkippedEntryReason] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SkippedEntryResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SkippedEntryResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SkippedEntryResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .skipped_entry_reason import SkippedEntryReason

        from .skipped_entry_reason import SkippedEntryReason

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_str_value()),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "eventSourceId": lambda n : setattr(self, 'event_source_id', n.get_str_value()),
            "firingId": lambda n : setattr(self, 'firing_id', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "occurredAt": lambda n : setattr(self, 'occurred_at', n.get_datetime_value()),
            "reason": lambda n : setattr(self, 'reason', n.get_enum_value(SkippedEntryReason)),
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
        writer.write_str_value("automationId", self.automation_id)
        writer.write_str_value("contactId", self.contact_id)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("eventSourceId", self.event_source_id)
        writer.write_str_value("firingId", self.firing_id)
        writer.write_str_value("id", self.id)
        writer.write_datetime_value("occurredAt", self.occurred_at)
        writer.write_enum_value("reason", self.reason)
        writer.write_additional_data_value(self.additional_data)
    

