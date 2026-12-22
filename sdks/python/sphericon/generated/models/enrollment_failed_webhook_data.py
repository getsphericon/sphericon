from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .enrollment_failed_webhook_data_email import EnrollmentFailedWebhookData_email
    from .enrollment_failure_kind import EnrollmentFailureKind

@dataclass
class EnrollmentFailedWebhookData(AdditionalDataHolder, BackedModel, Parsable):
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
    # The email property
    email: Optional[EnrollmentFailedWebhookData_email] = None
    # Matches the Enrollment across its beginning and terminal outcome.
    enrollment_id: Optional[str] = None
    # Why an Enrollment failed. A closed set: `invalid_body` (an HTTP step's body did not renderto valid JSON), `timeout` (no answer in time), `blocked_address` (the URL names an addressthis instance does not permit), `http_status` (a non-2xx answer, see `status`) and`network` (any other transport failure) and `execution` (another Step execution failure).
    failure_kind: Optional[EnrollmentFailureKind] = None
    # The last Step reached, when applicable.
    step_id: Optional[UUID] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EnrollmentFailedWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EnrollmentFailedWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EnrollmentFailedWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .enrollment_failed_webhook_data_email import EnrollmentFailedWebhookData_email
        from .enrollment_failure_kind import EnrollmentFailureKind

        from .enrollment_failed_webhook_data_email import EnrollmentFailedWebhookData_email
        from .enrollment_failure_kind import EnrollmentFailureKind

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_str_value()),
            "automationVersion": lambda n : setattr(self, 'automation_version', n.get_int_value()),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "email": lambda n : setattr(self, 'email', n.get_object_value(EnrollmentFailedWebhookData_email)),
            "enrollmentId": lambda n : setattr(self, 'enrollment_id', n.get_str_value()),
            "failureKind": lambda n : setattr(self, 'failure_kind', n.get_enum_value(EnrollmentFailureKind)),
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
        writer.write_object_value("email", self.email)
        writer.write_str_value("enrollmentId", self.enrollment_id)
        writer.write_enum_value("failureKind", self.failure_kind)
        writer.write_uuid_value("stepId", self.step_id)
        writer.write_additional_data_value(self.additional_data)
    

