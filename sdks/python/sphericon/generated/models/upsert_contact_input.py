from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_city import ContactCity
    from .contact_engagement_tracking_input import ContactEngagementTrackingInput
    from .country_code import CountryCode
    from .email_address import EmailAddress
    from .image_url import ImageUrl
    from .imported_consent_evidence import ImportedConsentEvidence
    from .json_object import JsonObject
    from .locale_tag import LocaleTag
    from .time_zone_name import TimeZoneName
    from .upsert_contact_input_birthday import UpsertContactInput_birthday
    from .upsert_contact_input_first_name import UpsertContactInput_firstName
    from .upsert_contact_input_last_name import UpsertContactInput_lastName
    from .upsert_contact_input_phone import UpsertContactInput_phone
    from .upsert_contact_input_subject_id import UpsertContactInput_subjectId

@dataclass
class UpsertContactInput(BackedModel, Parsable):
    """
    One contact to upsert, matched by its alias keys (subject id, email, phone). `subjectId` fillsonly a contact that has none. `email` and `phone` fill a contact that has none, and replace thoseof a contact found by its `subjectId`: a new address or phone another contact holds is left out,the rest of the item is written and the item carries the `keys_name_two_contacts` warning. A null`email` or `phone` clears nothing. Every other attribute given replaces the contact's, and nullclears it.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # https URL of the contact's photo
    avatar: Optional[ImageUrl] = None
    # Date of birth
    birthday: Optional[UpsertContactInput_birthday] = None
    # City
    city: Optional[ContactCity] = None
    # ISO 3166-1 alpha-2 country code
    country: Optional[CountryCode] = None
    # Typed custom field values keyed by the field's machine key, merged into the contact's. A newkey's first value sets the field's type: a boolean, a number, a date (an ISO string:`2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in theWorkspace time zone) or text. Send a date without time as a `YYYY-MM-DD` string, not aJavaScript `Date`: that serializes as UTC and lands on the previous day east of UTC. A valueof a field the workspace has whose type does not read it (`"42"` for a number field, anyobject, list or null) fails the item, naming the field
    custom_fields: Optional[JsonObject] = None
    # Email address — an alias key
    email: Optional[EmailAddress] = None
    # The evidence of the email consent the contact's address gave outside sphericon: records an`imported` email confirmation for the address, as `POST /confirmations` does, which a workspacerequiring confirmed opt-in needs to mail it. It lifts no opt-out, and a confirmation alreadystanding that is stronger stays. An item with it and no email fails
    email_consent: Optional[ImportedConsentEvidence] = None
    # The Engagement tracking consent the contact's Destinations gave outside sphericon, recorded as`imported`, as `POST /engagement-tracking-consents` does. An item with consent for its emailand no email fails, and so does one with consent for its phone and no phone
    engagement_tracking: Optional[ContactEngagementTrackingInput] = None
    # First name
    first_name: Optional[UpsertContactInput_firstName] = None
    # Last name
    last_name: Optional[UpsertContactInput_lastName] = None
    # BCP 47 language tag
    locale: Optional[LocaleTag] = None
    # Phone number — an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact's `country`; one that does not parse is refused on `phone`
    phone: Optional[UpsertContactInput_phone] = None
    # The evidence of the SMS consent the contact's phone gave outside sphericon: records an`imported` SMS confirmation for the phone, as `POST /confirmations` does. Without it a phonestays unreachable on SMS. An item with it and no phone fails
    sms_consent: Optional[ImportedConsentEvidence] = None
    # The customer's own user id — an alias key
    subject_id: Optional[UpsertContactInput_subjectId] = None
    # Names of Tags to add to the contact, each created on first use. A Tag the contact has stays asit is, and none is removed
    tags: Optional[list[str]] = None
    # IANA time zone identifier
    time_zone: Optional[TimeZoneName] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpsertContactInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpsertContactInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return UpsertContactInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_city import ContactCity
        from .contact_engagement_tracking_input import ContactEngagementTrackingInput
        from .country_code import CountryCode
        from .email_address import EmailAddress
        from .image_url import ImageUrl
        from .imported_consent_evidence import ImportedConsentEvidence
        from .json_object import JsonObject
        from .locale_tag import LocaleTag
        from .time_zone_name import TimeZoneName
        from .upsert_contact_input_birthday import UpsertContactInput_birthday
        from .upsert_contact_input_first_name import UpsertContactInput_firstName
        from .upsert_contact_input_last_name import UpsertContactInput_lastName
        from .upsert_contact_input_phone import UpsertContactInput_phone
        from .upsert_contact_input_subject_id import UpsertContactInput_subjectId

        from .contact_city import ContactCity
        from .contact_engagement_tracking_input import ContactEngagementTrackingInput
        from .country_code import CountryCode
        from .email_address import EmailAddress
        from .image_url import ImageUrl
        from .imported_consent_evidence import ImportedConsentEvidence
        from .json_object import JsonObject
        from .locale_tag import LocaleTag
        from .time_zone_name import TimeZoneName
        from .upsert_contact_input_birthday import UpsertContactInput_birthday
        from .upsert_contact_input_first_name import UpsertContactInput_firstName
        from .upsert_contact_input_last_name import UpsertContactInput_lastName
        from .upsert_contact_input_phone import UpsertContactInput_phone
        from .upsert_contact_input_subject_id import UpsertContactInput_subjectId

        fields: dict[str, Callable[[Any], None]] = {
            "avatar": lambda n : setattr(self, 'avatar', n.get_object_value(ImageUrl)),
            "birthday": lambda n : setattr(self, 'birthday', n.get_object_value(UpsertContactInput_birthday)),
            "city": lambda n : setattr(self, 'city', n.get_object_value(ContactCity)),
            "country": lambda n : setattr(self, 'country', n.get_object_value(CountryCode)),
            "customFields": lambda n : setattr(self, 'custom_fields', n.get_object_value(JsonObject)),
            "email": lambda n : setattr(self, 'email', n.get_object_value(EmailAddress)),
            "emailConsent": lambda n : setattr(self, 'email_consent', n.get_object_value(ImportedConsentEvidence)),
            "engagementTracking": lambda n : setattr(self, 'engagement_tracking', n.get_object_value(ContactEngagementTrackingInput)),
            "firstName": lambda n : setattr(self, 'first_name', n.get_object_value(UpsertContactInput_firstName)),
            "lastName": lambda n : setattr(self, 'last_name', n.get_object_value(UpsertContactInput_lastName)),
            "locale": lambda n : setattr(self, 'locale', n.get_object_value(LocaleTag)),
            "phone": lambda n : setattr(self, 'phone', n.get_object_value(UpsertContactInput_phone)),
            "smsConsent": lambda n : setattr(self, 'sms_consent', n.get_object_value(ImportedConsentEvidence)),
            "subjectId": lambda n : setattr(self, 'subject_id', n.get_object_value(UpsertContactInput_subjectId)),
            "tags": lambda n : setattr(self, 'tags', n.get_collection_of_primitive_values(str)),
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
        writer.write_object_value("emailConsent", self.email_consent)
        writer.write_object_value("engagementTracking", self.engagement_tracking)
        writer.write_object_value("firstName", self.first_name)
        writer.write_object_value("lastName", self.last_name)
        writer.write_object_value("locale", self.locale)
        writer.write_object_value("phone", self.phone)
        writer.write_object_value("smsConsent", self.sms_consent)
        writer.write_object_value("subjectId", self.subject_id)
        writer.write_collection_of_primitive_values("tags", self.tags)
        writer.write_object_value("timeZone", self.time_zone)
    

