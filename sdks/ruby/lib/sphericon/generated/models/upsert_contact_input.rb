# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One contact to upsert, matched by its alias keys (subject id, email, phone). `subjectId` fillsonly a contact that has none. `email` and `phone` fill a contact that has none, and replace thoseof a contact found by its `subjectId`: a new address or phone another contact holds is left out,the rest of the item is written and the item carries the `keys_name_two_contacts` warning. A null`email` or `phone` clears nothing. Every other attribute given replaces the contact's, and nullclears it.
      class UpsertContactInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # https URL of the contact's photo
        def avatar
          @backing_store.get("avatar")
        end

        def avatar=(value)
          @backing_store.set("avatar", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Date of birth
        def birthday
          @backing_store.get("birthday")
        end

        def birthday=(value)
          @backing_store.set("birthday", value)
        end

        # City
        def city
          @backing_store.get("city")
        end

        def city=(value)
          @backing_store.set("city", value)
        end

        # ISO 3166-1 alpha-2 country code
        def country
          @backing_store.get("country")
        end

        def country=(value)
          @backing_store.set("country", value)
        end

        # Typed custom field values keyed by the field's machine key, merged into the contact's. A newkey's first value sets the field's type: a boolean, a number, a date (an ISO string:`2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in theWorkspace time zone) or text. Send a date without time as a `YYYY-MM-DD` string, not aJavaScript `Date`: that serializes as UTC and lands on the previous day east of UTC. A valueof a field the workspace has whose type does not read it (`"42"` for a number field, anyobject, list or null) fails the item, naming the field
        def custom_fields
          @backing_store.get("customFields")
        end

        def custom_fields=(value)
          @backing_store.set("customFields", value)
        end

        # Email address — an alias key
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # The evidence of the email consent the contact's address gave outside sphericon: records an`imported` email confirmation for the address, as `POST /confirmations` does, which a workspacerequiring confirmed opt-in needs to mail it. It lifts no opt-out, and a confirmation alreadystanding that is stronger stays. An item with it and no email fails
        def email_consent
          @backing_store.get("emailConsent")
        end

        def email_consent=(value)
          @backing_store.set("emailConsent", value)
        end

        # The Engagement tracking consent the contact's Destinations gave outside sphericon, recorded as`imported`, as `POST /engagement-tracking-consents` does. An item with consent for its emailand no email fails, and so does one with consent for its phone and no phone
        def engagement_tracking
          @backing_store.get("engagementTracking")
        end

        def engagement_tracking=(value)
          @backing_store.set("engagementTracking", value)
        end

        # First name
        def first_name
          @backing_store.get("firstName")
        end

        def first_name=(value)
          @backing_store.set("firstName", value)
        end

        # Last name
        def last_name
          @backing_store.get("lastName")
        end

        def last_name=(value)
          @backing_store.set("lastName", value)
        end

        # BCP 47 language tag
        def locale
          @backing_store.get("locale")
        end

        def locale=(value)
          @backing_store.set("locale", value)
        end

        # Phone number — an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact's `country`; one that does not parse is refused on `phone`
        def phone
          @backing_store.get("phone")
        end

        def phone=(value)
          @backing_store.set("phone", value)
        end

        # The evidence of the SMS consent the contact's phone gave outside sphericon: records an`imported` SMS confirmation for the phone, as `POST /confirmations` does. Without it a phonestays unreachable on SMS. An item with it and no phone fails
        def sms_consent
          @backing_store.get("smsConsent")
        end

        def sms_consent=(value)
          @backing_store.set("smsConsent", value)
        end

        # The customer's own user id — an alias key
        def subject_id
          @backing_store.get("subjectId")
        end

        def subject_id=(value)
          @backing_store.set("subjectId", value)
        end

        # Names of Tags to add to the contact, each created on first use. A Tag the contact has stays asit is, and none is removed
        def tags
          @backing_store.get("tags")
        end

        def tags=(value)
          @backing_store.set("tags", value)
        end

        # IANA time zone identifier
        def time_zone
          @backing_store.get("timeZone")
        end

        def time_zone=(value)
          @backing_store.set("timeZone", value)
        end

        # Instantiates a new UpsertContactInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a upsert_contact_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          UpsertContactInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "avatar" => ->(n) { @backing_store.set("avatar", n.get_object_value(->(pn) { Sphericon::Generated::Models::ImageUrl.create_from_discriminator_value(pn) })) },
            "birthday" => ->(n) { @backing_store.set("birthday", n.get_object_value(->(pn) { Sphericon::Generated::Models::UpsertContactInputBirthday.create_from_discriminator_value(pn) })) },
            "city" => ->(n) { @backing_store.set("city", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactCity.create_from_discriminator_value(pn) })) },
            "country" => ->(n) { @backing_store.set("country", n.get_object_value(->(pn) { Sphericon::Generated::Models::CountryCode.create_from_discriminator_value(pn) })) },
            "customFields" => ->(n) { @backing_store.set("customFields", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailAddress.create_from_discriminator_value(pn) })) },
            "emailConsent" => ->(n) { @backing_store.set("emailConsent", n.get_object_value(->(pn) { Sphericon::Generated::Models::ImportedConsentEvidence.create_from_discriminator_value(pn) })) },
            "engagementTracking" => ->(n) { @backing_store.set("engagementTracking", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactEngagementTrackingInput.create_from_discriminator_value(pn) })) },
            "firstName" => ->(n) { @backing_store.set("firstName", n.get_object_value(->(pn) { Sphericon::Generated::Models::UpsertContactInputFirstName.create_from_discriminator_value(pn) })) },
            "lastName" => ->(n) { @backing_store.set("lastName", n.get_object_value(->(pn) { Sphericon::Generated::Models::UpsertContactInputLastName.create_from_discriminator_value(pn) })) },
            "locale" => ->(n) { @backing_store.set("locale", n.get_object_value(->(pn) { Sphericon::Generated::Models::LocaleTag.create_from_discriminator_value(pn) })) },
            "phone" => ->(n) { @backing_store.set("phone", n.get_object_value(->(pn) { Sphericon::Generated::Models::UpsertContactInputPhone.create_from_discriminator_value(pn) })) },
            "smsConsent" => ->(n) { @backing_store.set("smsConsent", n.get_object_value(->(pn) { Sphericon::Generated::Models::ImportedConsentEvidence.create_from_discriminator_value(pn) })) },
            "subjectId" => ->(n) { @backing_store.set("subjectId", n.get_object_value(->(pn) { Sphericon::Generated::Models::UpsertContactInputSubjectId.create_from_discriminator_value(pn) })) },
            "tags" => ->(n) { @backing_store.set("tags", n.get_collection_of_primitive_values(String)) },
            "timeZone" => ->(n) { @backing_store.set("timeZone", n.get_object_value(->(pn) { Sphericon::Generated::Models::TimeZoneName.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("avatar", @backing_store.get("avatar"))
          writer.write_object_value("birthday", @backing_store.get("birthday"))
          writer.write_object_value("city", @backing_store.get("city"))
          writer.write_object_value("country", @backing_store.get("country"))
          writer.write_object_value("customFields", @backing_store.get("customFields"))
          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_object_value("emailConsent", @backing_store.get("emailConsent"))
          writer.write_object_value("engagementTracking", @backing_store.get("engagementTracking"))
          writer.write_object_value("firstName", @backing_store.get("firstName"))
          writer.write_object_value("lastName", @backing_store.get("lastName"))
          writer.write_object_value("locale", @backing_store.get("locale"))
          writer.write_object_value("phone", @backing_store.get("phone"))
          writer.write_object_value("smsConsent", @backing_store.get("smsConsent"))
          writer.write_object_value("subjectId", @backing_store.get("subjectId"))
          writer.write_collection_of_primitive_values("tags", @backing_store.get("tags"))
          writer.write_object_value("timeZone", @backing_store.get("timeZone"))
        end
      end
    end
  end
end
