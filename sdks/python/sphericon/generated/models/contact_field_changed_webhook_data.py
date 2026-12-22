from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_core_field import ContactCoreField
    from .contact_event_field_kind import ContactEventFieldKind
    from .contact_field_changed_webhook_data_email import ContactFieldChangedWebhookData_email
    from .contact_field_changed_webhook_data_new_value import ContactFieldChangedWebhookData_newValue
    from .contact_field_operation import ContactFieldOperation

@dataclass
class ContactFieldChangedWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `contact.field_changed`
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    contact_id: Optional[str] = None
    # The coreField property
    core_field: Optional[ContactCoreField] = None
    # The customFieldKey property
    custom_field_key: Optional[str] = None
    # The email property
    email: Optional[ContactFieldChangedWebhookData_email] = None
    # The fieldKind property
    field_kind: Optional[ContactEventFieldKind] = None
    # The new typed value of a set operation. Omitted for a clear.
    new_value: Optional[ContactFieldChangedWebhookData_newValue] = None
    # The operation property
    operation: Optional[ContactFieldOperation] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactFieldChangedWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactFieldChangedWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactFieldChangedWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_core_field import ContactCoreField
        from .contact_event_field_kind import ContactEventFieldKind
        from .contact_field_changed_webhook_data_email import ContactFieldChangedWebhookData_email
        from .contact_field_changed_webhook_data_new_value import ContactFieldChangedWebhookData_newValue
        from .contact_field_operation import ContactFieldOperation

        from .contact_core_field import ContactCoreField
        from .contact_event_field_kind import ContactEventFieldKind
        from .contact_field_changed_webhook_data_email import ContactFieldChangedWebhookData_email
        from .contact_field_changed_webhook_data_new_value import ContactFieldChangedWebhookData_newValue
        from .contact_field_operation import ContactFieldOperation

        fields: dict[str, Callable[[Any], None]] = {
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "coreField": lambda n : setattr(self, 'core_field', n.get_enum_value(ContactCoreField)),
            "customFieldKey": lambda n : setattr(self, 'custom_field_key', n.get_str_value()),
            "email": lambda n : setattr(self, 'email', n.get_object_value(ContactFieldChangedWebhookData_email)),
            "fieldKind": lambda n : setattr(self, 'field_kind', n.get_enum_value(ContactEventFieldKind)),
            "newValue": lambda n : setattr(self, 'new_value', n.get_object_value(ContactFieldChangedWebhookData_newValue)),
            "operation": lambda n : setattr(self, 'operation', n.get_enum_value(ContactFieldOperation)),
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
        writer.write_str_value("contactId", self.contact_id)
        writer.write_enum_value("coreField", self.core_field)
        writer.write_str_value("customFieldKey", self.custom_field_key)
        writer.write_object_value("email", self.email)
        writer.write_enum_value("fieldKind", self.field_kind)
        writer.write_object_value("newValue", self.new_value)
        writer.write_enum_value("operation", self.operation)
        writer.write_additional_data_value(self.additional_data)
    

