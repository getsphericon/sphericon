from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .enrollment_exit_reason import EnrollmentExitReason
    from .enrollment_exit_webhook_data_email import EnrollmentExitWebhookData_email

@dataclass
class EnrollmentExitWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    automation_id: Optional[str] = None
    # The Automation version on which the Enrollment began.
    automation_version: Optional[int] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    contact_id: Optional[str] = None
    # The Event action that decided the exit or goal, when one did.
    deciding_action: Optional[str] = None
    # The email property
    email: Optional[EnrollmentExitWebhookData_email] = None
    # Matches the Enrollment across its beginning and terminal outcome.
    enrollment_id: Optional[str] = None
    # What exited an Enrollment before it completed.
    reason: Optional[EnrollmentExitReason] = None
    # The last Step reached, when applicable.
    step_id: Optional[UUID] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EnrollmentExitWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EnrollmentExitWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EnrollmentExitWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .enrollment_exit_reason import EnrollmentExitReason
        from .enrollment_exit_webhook_data_email import EnrollmentExitWebhookData_email

        from .enrollment_exit_reason import EnrollmentExitReason
        from .enrollment_exit_webhook_data_email import EnrollmentExitWebhookData_email

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_str_value()),
            "automationVersion": lambda n : setattr(self, 'automation_version', n.get_int_value()),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "decidingAction": lambda n : setattr(self, 'deciding_action', n.get_str_value()),
            "email": lambda n : setattr(self, 'email', n.get_object_value(EnrollmentExitWebhookData_email)),
            "enrollmentId": lambda n : setattr(self, 'enrollment_id', n.get_str_value()),
            "reason": lambda n : setattr(self, 'reason', n.get_enum_value(EnrollmentExitReason)),
            "stepId": lambda n : setattr(self, 'step_id', n.get_uuid_value()),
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
        writer.write_int_value("automationVersion", self.automation_version)
        writer.write_str_value("contactId", self.contact_id)
        writer.write_str_value("decidingAction", self.deciding_action)
        writer.write_object_value("email", self.email)
        writer.write_str_value("enrollmentId", self.enrollment_id)
        writer.write_enum_value("reason", self.reason)
        writer.write_uuid_value("stepId", self.step_id)
        writer.write_additional_data_value(self.additional_data)
    

