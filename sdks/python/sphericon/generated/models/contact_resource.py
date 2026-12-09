from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_resource_custom_fields import ContactResource_customFields

@dataclass
class ContactResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    Contact resource
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # https URL of the contact's photo
    avatar: Optional[str] = None
    # Date of birth
    birthday: Optional[datetime.date] = None
    # City
    city: Optional[str] = None
    # ISO 3166-1 alpha-2 country code
    country: Optional[str] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # Typed custom field values keyed by the field's machine key
    custom_fields: Optional[ContactResource_customFields] = None
    # Email address — an alias key. May be null for anonymous contacts.
    email: Optional[str] = None
    # First name
    first_name: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # Last name
    last_name: Optional[str] = None
    # BCP 47 language tag of the language the contact reads in
    locale: Optional[str] = None
    # Phone number in E.164 (`+14155550100`) — an alias key. May be null.
    phone: Optional[str] = None
    # The revision of the state this answer shows (ADR 0119): an update names it. Every write of the contact moves it: an update, an Identify or import that changes it, a tag applied or removed
    revision: Optional[int] = None
    # The customer's own user id — an alias key. May be null.
    subject_id: Optional[str] = None
    # IANA time zone identifier
    time_zone: Optional[str] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_resource_custom_fields import ContactResource_customFields

        from .contact_resource_custom_fields import ContactResource_customFields

        fields: dict[str, Callable[[Any], None]] = {
            "avatar": lambda n : setattr(self, 'avatar', n.get_str_value()),
            "birthday": lambda n : setattr(self, 'birthday', n.get_date_value()),
            "city": lambda n : setattr(self, 'city', n.get_str_value()),
            "country": lambda n : setattr(self, 'country', n.get_str_value()),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "customFields": lambda n : setattr(self, 'custom_fields', n.get_object_value(ContactResource_customFields)),
            "email": lambda n : setattr(self, 'email', n.get_str_value()),
            "firstName": lambda n : setattr(self, 'first_name', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "lastName": lambda n : setattr(self, 'last_name', n.get_str_value()),
            "locale": lambda n : setattr(self, 'locale', n.get_str_value()),
            "phone": lambda n : setattr(self, 'phone', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "subjectId": lambda n : setattr(self, 'subject_id', n.get_str_value()),
            "timeZone": lambda n : setattr(self, 'time_zone', n.get_str_value()),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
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
        writer.write_str_value("avatar", self.avatar)
        writer.write_date_value("birthday", self.birthday)
        writer.write_str_value("city", self.city)
        writer.write_str_value("country", self.country)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("customFields", self.custom_fields)
        writer.write_str_value("email", self.email)
        writer.write_str_value("firstName", self.first_name)
        writer.write_str_value("id", self.id)
        writer.write_str_value("lastName", self.last_name)
        writer.write_str_value("locale", self.locale)
        writer.write_str_value("phone", self.phone)
        writer.write_int_value("revision", self.revision)
        writer.write_str_value("subjectId", self.subject_id)
        writer.write_str_value("timeZone", self.time_zone)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

