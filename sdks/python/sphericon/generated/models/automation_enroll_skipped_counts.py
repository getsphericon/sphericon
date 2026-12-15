from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class AutomationEnrollSkippedCounts(AdditionalDataHolder, BackedModel, Parsable):
    """
    How many entries an Enroll step skipped, by reason. They are the entry checks' reasons, in their order, `inactiveTarget`, the target being inactive or archived, and `dateTrigger`, the target's live version having a date Trigger: no check is made then, and nothing is recorded in the target.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Contact had an active Enrollment in the target
    active_enrollment: Optional[int] = None
    # The Contact's previous Enrollment in the target began sooner than its cooldown
    cooldown: Optional[int] = None
    # The enrolling Enrollment's chain already passed through the target
    cycle: Optional[int] = None
    # The target's live version has a date Trigger, which only its occurrences enroll into, so no entry check was made
    date_trigger: Optional[int] = None
    # The Contact had 10 active Enrollments in the keyed target, or 10 begun in a day
    enrollment_ceiling: Optional[int] = None
    # The target was inactive or archived, so no entry check was made
    inactive_target: Optional[int] = None
    # The entry was refused as no key: the Event copied lacks the property the target's Enrollment key names
    no_enrollment_key: Optional[int] = None
    # The Contact had been enrolled in the target before, under its `once` Entry policy
    once: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationEnrollSkippedCounts:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationEnrollSkippedCounts
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationEnrollSkippedCounts()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "activeEnrollment": lambda n : setattr(self, 'active_enrollment', n.get_int_value()),
            "cooldown": lambda n : setattr(self, 'cooldown', n.get_int_value()),
            "cycle": lambda n : setattr(self, 'cycle', n.get_int_value()),
            "dateTrigger": lambda n : setattr(self, 'date_trigger', n.get_int_value()),
            "enrollmentCeiling": lambda n : setattr(self, 'enrollment_ceiling', n.get_int_value()),
            "inactiveTarget": lambda n : setattr(self, 'inactive_target', n.get_int_value()),
            "noEnrollmentKey": lambda n : setattr(self, 'no_enrollment_key', n.get_int_value()),
            "once": lambda n : setattr(self, 'once', n.get_int_value()),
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
        writer.write_int_value("dateTrigger", self.date_trigger)
        writer.write_int_value("enrollmentCeiling", self.enrollment_ceiling)
        writer.write_int_value("inactiveTarget", self.inactive_target)
        writer.write_int_value("noEnrollmentKey", self.no_enrollment_key)
        writer.write_int_value("once", self.once)
        writer.write_additional_data_value(self.additional_data)
    

