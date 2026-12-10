# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes ContactExportContactBirthdayMember1, Date
      class ContactExportContactBirthday
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type ContactExportContactBirthdayMember1
        def contact_export_contact_birthday_member1
          @backing_store.get("ContactExportContact_birthdayMember1")
        end

        def contact_export_contact_birthday_member1=(value)
          @backing_store.set("ContactExportContact_birthdayMember1", value)
        end

        # Composed type representation for type Date
        def date_only
          @backing_store.get("DateOnly")
        end

        def date_only=(value)
          @backing_store.set("DateOnly", value)
        end

        # Instantiates a new ContactExportContactBirthday and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_export_contact_birthday
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = ContactExportContactBirthday.new
          val_date_only = parse_node.get_date_value
          if !val_date_only.nil?
            result.date_only = val_date_only
          else
            result.contact_export_contact_birthday_member1 = Sphericon::Generated::Models::ContactExportContactBirthdayMember1.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("ContactExportContact_birthdayMember1")) if @backing_store.get("ContactExportContact_birthdayMember1")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          if !@backing_store.get("DateOnly").nil?
            writer.write_date_value(nil, @backing_store.get("DateOnly"))
          else
            composed_values = [@backing_store.get("ContactExportContact_birthdayMember1")].compact
            writer.write_object_value(nil, *composed_values) unless composed_values.empty?
          end
        end
      end
    end
  end
end
