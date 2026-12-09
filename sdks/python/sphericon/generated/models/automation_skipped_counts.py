from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class AutomationSkippedCounts(AdditionalDataHolder, BackedModel, Parsable):
    """
    How many entries into an automation were skipped, by reason
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Entries whose Event occurred while an enrollment of the contact was active
    active_enrollment: Optional[int] = None
    # Entries sooner after the beginning of the contact's previous enrollment than the cooldown
    cooldown: Optional[int] = None
    # Entries caused by a chain of events that already passed through the automation
    cycle: Optional[int] = None
    # Entries of a contact that had 10 active enrollments in the keyed automation, or 10 begun in aday
    enrollment_ceiling: Optional[int] = None
    # Occurrences of a date Trigger (ADR 0126) the scheduler reached 24 hours late or more whiletheir date was already set at their moment, which enroll no one; a date set after itsoccurrence counts nothing
    missed: Optional[int] = None
    # Entries whose Event lacked the property the automation's Enrollment key names
    no_enrollment_key: Optional[int] = None
    # Entries of a contact enrolled in the automation before, which enrolls a contact once
    once: Optional[int] = None
    # Occurrences of a date Trigger whose date was set through an Agent connection without mcp:send, whichenroll no one while it stays so; a later write of another value without the mark may still enroll the sameoccurrence within 24 hours, which then counts as entered too
    send_locked: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationSkippedCounts:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationSkippedCounts
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationSkippedCounts()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "activeEnrollment": lambda n : setattr(self, 'active_enrollment', n.get_int_value()),
            "cooldown": lambda n : setattr(self, 'cooldown', n.get_int_value()),
            "cycle": lambda n : setattr(self, 'cycle', n.get_int_value()),
            "enrollmentCeiling": lambda n : setattr(self, 'enrollment_ceiling', n.get_int_value()),
            "missed": lambda n : setattr(self, 'missed', n.get_int_value()),
            "noEnrollmentKey": lambda n : setattr(self, 'no_enrollment_key', n.get_int_value()),
            "once": lambda n : setattr(self, 'once', n.get_int_value()),
            "sendLocked": lambda n : setattr(self, 'send_locked', n.get_int_value()),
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
        writer.write_int_value("activeEnrollment", self.active_enrollment)
        writer.write_int_value("cooldown", self.cooldown)
        writer.write_int_value("cycle", self.cycle)
        writer.write_int_value("enrollmentCeiling", self.enrollment_ceiling)
        writer.write_int_value("missed", self.missed)
        writer.write_int_value("noEnrollmentKey", self.no_enrollment_key)
        writer.write_int_value("once", self.once)
        writer.write_int_value("sendLocked", self.send_locked)
        writer.write_additional_data_value(self.additional_data)
    

