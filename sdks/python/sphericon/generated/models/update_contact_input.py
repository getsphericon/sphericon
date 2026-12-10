from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_city import ContactCity
    from .country_code import CountryCode
    from .email_address import EmailAddress
    from .image_url import ImageUrl
    from .json_object import JsonObject
    from .locale_tag import LocaleTag
    from .time_zone_name import TimeZoneName
    from .update_contact_input_birthday import UpdateContactInput_birthday
    from .update_contact_input_first_name import UpdateContactInput_firstName
    from .update_contact_input_last_name import UpdateContactInput_lastName
    from .update_contact_input_phone import UpdateContactInput_phone
    from .update_contact_input_subject_id import UpdateContactInput_subjectId

@dataclass
class UpdateContactInput(BackedModel, Parsable):
    """
    Request body for updating a contact, a JSON Merge Patch (ADR 0222): a field it leaves out keepsits value and `null` clears it. The Contact's Revision is the request's `If-Match`, not a field.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # https URL of the contact's photo
    avatar: Optional[ImageUrl] = None
    # Date of birth
    birthday: Optional[UpdateContactInput_birthday] = None
    # City
    city: Optional[ContactCity] = None
    # ISO 3166-1 alpha-2 country code
    country: Optional[CountryCode] = None
    # Typed custom field values keyed by the field's machine key. A new key's first value sets thefield's type: a boolean, a number, a date (an ISO string: `2026-01-15T10:00:00Z`,`2026-01-15T10:00:00` or `2026-01-15`, the last two read in the Workspace time zone) or text.Send a date without time as a `YYYY-MM-DD` string, not a JavaScript `Date`: that serializesas UTC and lands on the previous day east of UTC
    custom_fields: Optional[JsonObject] = None
    # Email address — an alias key
    email: Optional[EmailAddress] = None
    # First name
    first_name: Optional[UpdateContactInput_firstName] = None
    # Last name
    last_name: Optional[UpdateContactInput_lastName] = None
    # BCP 47 language tag of the language the contact reads in
    locale: Optional[LocaleTag] = None
    # Phone number — an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact's `country`; one that does not parse is refused on `phone`
    phone: Optional[UpdateContactInput_phone] = None
    # The customer's own user id — an alias key
    subject_id: Optional[UpdateContactInput_subjectId] = None
    # IANA time zone identifier
    time_zone: Optional[TimeZoneName] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpdateContactInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpdateContactInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return UpdateContactInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_city import ContactCity
        from .country_code import CountryCode
        from .email_address import EmailAddress
        from .image_url import ImageUrl
        from .json_object import JsonObject
        from .locale_tag import LocaleTag
        from .time_zone_name import TimeZoneName
        from .update_contact_input_birthday import UpdateContactInput_birthday
        from .update_contact_input_first_name import UpdateContactInput_firstName
        from .update_contact_input_last_name import UpdateContactInput_lastName
        from .update_contact_input_phone import UpdateContactInput_phone
        from .update_contact_input_subject_id import UpdateContactInput_subjectId

        from .contact_city import ContactCity
        from .country_code import CountryCode
        from .email_address import EmailAddress
        from .image_url import ImageUrl
        from .json_object import JsonObject
        from .locale_tag import LocaleTag
        from .time_zone_name import TimeZoneName
        from .update_contact_input_birthday import UpdateContactInput_birthday
        from .update_contact_input_first_name import UpdateContactInput_firstName
        from .update_contact_input_last_name import UpdateContactInput_lastName
        from .update_contact_input_phone import UpdateContactInput_phone
        from .update_contact_input_subject_id import UpdateContactInput_subjectId

        fields: dict[str, Callable[[Any], None]] = {
            "avatar": lambda n : setattr(self, 'avatar', n.get_object_value(ImageUrl)),
            "birthday": lambda n : setattr(self, 'birthday', n.get_object_value(UpdateContactInput_birthday)),
            "city": lambda n : setattr(self, 'city', n.get_object_value(ContactCity)),
            "country": lambda n : setattr(self, 'country', n.get_object_value(CountryCode)),
            "customFields": lambda n : setattr(self, 'custom_fields', n.get_object_value(JsonObject)),
            "email": lambda n : setattr(self, 'email', n.get_object_value(EmailAddress)),
            "firstName": lambda n : setattr(self, 'first_name', n.get_object_value(UpdateContactInput_firstName)),
            "lastName": lambda n : setattr(self, 'last_name', n.get_object_value(UpdateContactInput_lastName)),
            "locale": lambda n : setattr(self, 'locale', n.get_object_value(LocaleTag)),
            "phone": lambda n : setattr(self, 'phone', n.get_object_value(UpdateContactInput_phone)),
            "subjectId": lambda n : setattr(self, 'subject_id', n.get_object_value(UpdateContactInput_subjectId)),
            "timeZone": lambda n : setattr(self, 'time_zone', n.get_object_value(TimeZoneName)),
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
        writer.write_object_value("customFields", self.custom_fields)
        writer.write_object_value("email", self.email)
        writer.write_object_value("firstName", self.first_name)
        writer.write_object_value("lastName", self.last_name)
        writer.write_object_value("locale", self.locale)
        writer.write_object_value("phone", self.phone)
        writer.write_object_value("subjectId", self.subject_id)
        writer.write_object_value("timeZone", self.time_zone)
    

