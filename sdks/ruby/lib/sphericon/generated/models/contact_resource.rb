# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Contact resource
      class ContactResource
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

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

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # Typed custom field values keyed by the field's machine key
        def custom_fields
          @backing_store.get("customFields")
        end

        def custom_fields=(value)
          @backing_store.set("customFields", value)
        end

        # Email address — an alias key. May be null for anonymous contacts.
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # First name
        def first_name
          @backing_store.get("firstName")
        end

        def first_name=(value)
          @backing_store.set("firstName", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # Last name
        def last_name
          @backing_store.get("lastName")
        end

        def last_name=(value)
          @backing_store.set("lastName", value)
        end

        # BCP 47 language tag of the language the contact reads in
        def locale
          @backing_store.get("locale")
        end

        def locale=(value)
          @backing_store.set("locale", value)
        end

        # Phone number in E.164 (`+14155550100`) — an alias key. May be null.
        def phone
          @backing_store.get("phone")
        end

        def phone=(value)
          @backing_store.set("phone", value)
        end

        # The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. Every write of the contact moves it: an update, an Identify or import that changes it, a tag applied or removed
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # The customer's own user id — an alias key. May be null.
        def subject_id
          @backing_store.get("subjectId")
        end

        def subject_id=(value)
          @backing_store.set("subjectId", value)
        end

        # IANA time zone identifier
        def time_zone
          @backing_store.get("timeZone")
        end

        def time_zone=(value)
          @backing_store.set("timeZone", value)
        end

        # Last update timestamp
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Instantiates a new ContactResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "avatar" => ->(n) { @backing_store.set("avatar", n.get_object_value(->(pn) { Sphericon::Generated::Models::ImageUrl.create_from_discriminator_value(pn) })) },
            "birthday" => ->(n) { @backing_store.set("birthday", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactResourceBirthday.create_from_discriminator_value(pn) })) },
            "city" => ->(n) { @backing_store.set("city", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactCity.create_from_discriminator_value(pn) })) },
            "country" => ->(n) { @backing_store.set("country", n.get_object_value(->(pn) { Sphericon::Generated::Models::CountryCode.create_from_discriminator_value(pn) })) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "customFields" => ->(n) { @backing_store.set("customFields", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailAddress.create_from_discriminator_value(pn) })) },
            "firstName" => ->(n) { @backing_store.set("firstName", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactResourceFirstName.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "lastName" => ->(n) { @backing_store.set("lastName", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactResourceLastName.create_from_discriminator_value(pn) })) },
            "locale" => ->(n) { @backing_store.set("locale", n.get_object_value(->(pn) { Sphericon::Generated::Models::LocaleTag.create_from_discriminator_value(pn) })) },
            "phone" => ->(n) { @backing_store.set("phone", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactResourcePhone.create_from_discriminator_value(pn) })) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "subjectId" => ->(n) { @backing_store.set("subjectId", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactResourceSubjectId.create_from_discriminator_value(pn) })) },
            "timeZone" => ->(n) { @backing_store.set("timeZone", n.get_object_value(->(pn) { Sphericon::Generated::Models::TimeZoneName.create_from_discriminator_value(pn) })) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_date_time_value) }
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
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_object_value("customFields", @backing_store.get("customFields"))
          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_object_value("firstName", @backing_store.get("firstName"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_object_value("lastName", @backing_store.get("lastName"))
          writer.write_object_value("locale", @backing_store.get("locale"))
          writer.write_object_value("phone", @backing_store.get("phone"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_object_value("subjectId", @backing_store.get("subjectId"))
          writer.write_object_value("timeZone", @backing_store.get("timeZone"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
