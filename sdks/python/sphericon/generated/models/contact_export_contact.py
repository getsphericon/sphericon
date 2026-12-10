from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_export_contact_avatar import ContactExportContact_avatar
    from .contact_export_contact_birthday import ContactExportContact_birthday
    from .contact_export_contact_city import ContactExportContact_city
    from .contact_export_contact_country import ContactExportContact_country
    from .contact_export_contact_email import ContactExportContact_email
    from .contact_export_contact_first_name import ContactExportContact_firstName
    from .contact_export_contact_last_name import ContactExportContact_lastName
    from .contact_export_contact_locale import ContactExportContact_locale
    from .contact_export_contact_phone import ContactExportContact_phone
    from .contact_export_contact_subject_id import ContactExportContact_subjectId
    from .contact_export_contact_time_zone import ContactExportContact_timeZone
    from .contact_export_source import ContactExportSource
    from .json_object import JsonObject

@dataclass
class ContactExportContact(AdditionalDataHolder, BackedModel, Parsable):
    """
    The contact itself
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # https URL of the contact's photo
    avatar: Optional[ContactExportContact_avatar] = None
    # Date of birth
    birthday: Optional[ContactExportContact_birthday] = None
    # City
    city: Optional[ContactExportContact_city] = None
    # ISO 3166-1 alpha-2 country code
    country: Optional[ContactExportContact_country] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # Typed custom field values keyed by the field's machine key
    custom_fields: Optional[JsonObject] = None
    # Email address
    email: Optional[ContactExportContact_email] = None
    # Given name
    first_name: Optional[ContactExportContact_firstName] = None
    # Unique identifier
    id: Optional[str] = None
    # Family name
    last_name: Optional[ContactExportContact_lastName] = None
    # BCP 47 language tag
    locale: Optional[ContactExportContact_locale] = None
    # Phone number
    phone: Optional[ContactExportContact_phone] = None
    # The door the contact came through
    source: Optional[ContactExportSource] = None
    # Canonical subject identifier
    subject_id: Optional[ContactExportContact_subjectId] = None
    # IANA time zone identifier
    time_zone: Optional[ContactExportContact_timeZone] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactExportContact:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactExportContact
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactExportContact()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_export_contact_avatar import ContactExportContact_avatar
        from .contact_export_contact_birthday import ContactExportContact_birthday
        from .contact_export_contact_city import ContactExportContact_city
        from .contact_export_contact_country import ContactExportContact_country
        from .contact_export_contact_email import ContactExportContact_email
        from .contact_export_contact_first_name import ContactExportContact_firstName
        from .contact_export_contact_last_name import ContactExportContact_lastName
        from .contact_export_contact_locale import ContactExportContact_locale
        from .contact_export_contact_phone import ContactExportContact_phone
        from .contact_export_contact_subject_id import ContactExportContact_subjectId
        from .contact_export_contact_time_zone import ContactExportContact_timeZone
        from .contact_export_source import ContactExportSource
        from .json_object import JsonObject

        from .contact_export_contact_avatar import ContactExportContact_avatar
        from .contact_export_contact_birthday import ContactExportContact_birthday
        from .contact_export_contact_city import ContactExportContact_city
        from .contact_export_contact_country import ContactExportContact_country
        from .contact_export_contact_email import ContactExportContact_email
        from .contact_export_contact_first_name import ContactExportContact_firstName
        from .contact_export_contact_last_name import ContactExportContact_lastName
        from .contact_export_contact_locale import ContactExportContact_locale
        from .contact_export_contact_phone import ContactExportContact_phone
        from .contact_export_contact_subject_id import ContactExportContact_subjectId
        from .contact_export_contact_time_zone import ContactExportContact_timeZone
        from .contact_export_source import ContactExportSource
        from .json_object import JsonObject

        fields: dict[str, Callable[[Any], None]] = {
            "avatar": lambda n : setattr(self, 'avatar', n.get_object_value(ContactExportContact_avatar)),
            "birthday": lambda n : setattr(self, 'birthday', n.get_object_value(ContactExportContact_birthday)),
            "city": lambda n : setattr(self, 'city', n.get_object_value(ContactExportContact_city)),
            "country": lambda n : setattr(self, 'country', n.get_object_value(ContactExportContact_country)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "customFields": lambda n : setattr(self, 'custom_fields', n.get_object_value(JsonObject)),
            "email": lambda n : setattr(self, 'email', n.get_object_value(ContactExportContact_email)),
            "firstName": lambda n : setattr(self, 'first_name', n.get_object_value(ContactExportContact_firstName)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "lastName": lambda n : setattr(self, 'last_name', n.get_object_value(ContactExportContact_lastName)),
            "locale": lambda n : setattr(self, 'locale', n.get_object_value(ContactExportContact_locale)),
            "phone": lambda n : setattr(self, 'phone', n.get_object_value(ContactExportContact_phone)),
            "source": lambda n : setattr(self, 'source', n.get_enum_value(ContactExportSource)),
            "subjectId": lambda n : setattr(self, 'subject_id', n.get_object_value(ContactExportContact_subjectId)),
            "timeZone": lambda n : setattr(self, 'time_zone', n.get_object_value(ContactExportContact_timeZone)),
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
        writer.write_object_value("avatar", self.avatar)
        writer.write_object_value("birthday", self.birthday)
        writer.write_object_value("city", self.city)
        writer.write_object_value("country", self.country)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("customFields", self.custom_fields)
        writer.write_object_value("email", self.email)
        writer.write_object_value("firstName", self.first_name)
        writer.write_str_value("id", self.id)
        writer.write_object_value("lastName", self.last_name)
        writer.write_object_value("locale", self.locale)
        writer.write_object_value("phone", self.phone)
        writer.write_enum_value("source", self.source)
        writer.write_object_value("subjectId", self.subject_id)
        writer.write_object_value("timeZone", self.time_zone)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

