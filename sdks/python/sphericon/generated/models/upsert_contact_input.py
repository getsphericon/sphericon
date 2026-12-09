from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_engagement_tracking_input import ContactEngagementTrackingInput
    from .imported_consent_evidence import ImportedConsentEvidence
    from .upsert_contact_input_custom_fields import UpsertContactInput_customFields

@dataclass
class UpsertContactInput(BackedModel, Parsable):
    """
    One contact to upsert, matched by its alias keys (subject id, email, phone). An alias key fillsonly a contact that has none; every other attribute given replaces the contact's, and null clearsit.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # https URL of the contact's photo
    avatar: Optional[str] = None
    # Date of birth
    birthday: Optional[datetime.date] = None
    # City
    city: Optional[str] = None
    # ISO 3166-1 alpha-2 country code
    country: Optional[str] = None
    # Typed custom field values keyed by the field's machine key, merged into the contact's. A newkey's first value sets the field's type: a boolean, a number, a date (an ISO string:`2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in theWorkspace time zone) or text. Send a date without time as a `YYYY-MM-DD` string, not aJavaScript `Date`: that serializes as UTC and lands on the previous day east of UTC. A valueof a field the workspace has whose type does not read it (`"42"` for a number field, anyobject, list or null) fails the item, naming the field
    custom_fields: Optional[UpsertContactInput_customFields] = None
    # Email address — an alias key
    email: Optional[str] = None
    # The evidence of the email consent the contact's address gave outside sphericon: records an`imported` email confirmation for the address, as `POST /confirmations` does, which a workspacerequiring confirmed opt-in needs to mail it. It lifts no opt-out, and a confirmation alreadystanding that is stronger stays. An item with it and no email fails
    email_consent: Optional[ImportedConsentEvidence] = None
    # The Engagement tracking consent the contact's Destinations gave outside sphericon, recorded as`imported`, as `POST /engagement-tracking-consents` does. An item with consent for its emailand no email fails, and so does one with consent for its phone and no phone
    engagement_tracking: Optional[ContactEngagementTrackingInput] = None
    # First name
    first_name: Optional[str] = None
    # Last name
    last_name: Optional[str] = None
    # BCP 47 language tag
    locale: Optional[str] = None
    # Phone number — an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact's `country`; one that does not parse is refused on `phone`
    phone: Optional[str] = None
    # The evidence of the SMS consent the contact's phone gave outside sphericon: records an`imported` SMS confirmation for the phone, as `POST /confirmations` does. Without it a phonestays unreachable on SMS. An item with it and no phone fails
    sms_consent: Optional[ImportedConsentEvidence] = None
    # The customer's own user id — an alias key
    subject_id: Optional[str] = None
    # Names of Tags to add to the contact, each created on first use. A Tag the contact has stays asit is, and none is removed
    tags: Optional[list[str]] = None
    # IANA time zone identifier
    time_zone: Optional[str] = None
    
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
        from .contact_engagement_tracking_input import ContactEngagementTrackingInput
        from .imported_consent_evidence import ImportedConsentEvidence
        from .upsert_contact_input_custom_fields import UpsertContactInput_customFields

        from .contact_engagement_tracking_input import ContactEngagementTrackingInput
        from .imported_consent_evidence import ImportedConsentEvidence
        from .upsert_contact_input_custom_fields import UpsertContactInput_customFields

        fields: dict[str, Callable[[Any], None]] = {
            "avatar": lambda n : setattr(self, 'avatar', n.get_str_value()),
            "birthday": lambda n : setattr(self, 'birthday', n.get_date_value()),
            "city": lambda n : setattr(self, 'city', n.get_str_value()),
            "country": lambda n : setattr(self, 'country', n.get_str_value()),
            "customFields": lambda n : setattr(self, 'custom_fields', n.get_object_value(UpsertContactInput_customFields)),
            "email": lambda n : setattr(self, 'email', n.get_str_value()),
            "emailConsent": lambda n : setattr(self, 'email_consent', n.get_object_value(ImportedConsentEvidence)),
            "engagementTracking": lambda n : setattr(self, 'engagement_tracking', n.get_object_value(ContactEngagementTrackingInput)),
            "firstName": lambda n : setattr(self, 'first_name', n.get_str_value()),
            "lastName": lambda n : setattr(self, 'last_name', n.get_str_value()),
            "locale": lambda n : setattr(self, 'locale', n.get_str_value()),
            "phone": lambda n : setattr(self, 'phone', n.get_str_value()),
            "smsConsent": lambda n : setattr(self, 'sms_consent', n.get_object_value(ImportedConsentEvidence)),
            "subjectId": lambda n : setattr(self, 'subject_id', n.get_str_value()),
            "tags": lambda n : setattr(self, 'tags', n.get_collection_of_primitive_values(str)),
            "timeZone": lambda n : setattr(self, 'time_zone', n.get_str_value()),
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
        writer.write_object_value("customFields", self.custom_fields)
        writer.write_str_value("email", self.email)
        writer.write_object_value("emailConsent", self.email_consent)
        writer.write_object_value("engagementTracking", self.engagement_tracking)
        writer.write_str_value("firstName", self.first_name)
        writer.write_str_value("lastName", self.last_name)
        writer.write_str_value("locale", self.locale)
        writer.write_str_value("phone", self.phone)
        writer.write_object_value("smsConsent", self.sms_consent)
        writer.write_str_value("subjectId", self.subject_id)
        writer.write_collection_of_primitive_values("tags", self.tags)
        writer.write_str_value("timeZone", self.time_zone)
    

