# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Trigger that enrolls a Contact on a date it holds (ADR 0126): on each anniversary of itsbirthday or of a datetime Custom field, or once on such a field, `offsetDays` before or after it,at `localTime` in the Contact's time zone, or in the Workspace time zone when the Contact has novalid one. A yearly date enrolls a Contact at most once per anniversary year, the year of the datethe offset counts from, and a once date at most once ever; an occurrence while the previousenrollment is still active is skipped. Only occurrences after the automation was publishedenroll, at most 24 hours late, and the enrollment begins at the occurrence's moment with notriggering Event. A date Trigger has no entry policy, cooldown or Enrollment key, and no rule'senroll action may name its automation.
      class DateTrigger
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

        # Stores model information.
        attr_accessor :backing_store

        # The date the occurrences come from
        def field
          @backing_store.get("field")
        end

        def field=(value)
          @backing_store.set("field", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The time of day of each occurrence, in the Contact's time zone
        def local_time
          @backing_store.get("localTime")
        end

        def local_time=(value)
          @backing_store.set("localTime", value)
        end

        # Days before (negative) or after the date
        def offset_days
          @backing_store.get("offsetDays")
        end

        def offset_days=(value)
          @backing_store.set("offsetDays", value)
        end

        # Every year, or once
        def recurrence
          @backing_store.get("recurrence")
        end

        def recurrence=(value)
          @backing_store.set("recurrence", value)
        end

        # Instantiates a new DateTrigger and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a date_trigger
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          DateTrigger.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "field" => ->(n) { @backing_store.set("field", n.get_object_value(->(pn) { Sphericon::Generated::Models::DateField.create_from_discriminator_value(pn) })) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::DateTriggerKind)) },
            "localTime" => ->(n) { @backing_store.set("localTime", n.get_string_value) },
            "offsetDays" => ->(n) { @backing_store.set("offsetDays", n.get_number_value) },
            "recurrence" => ->(n) { @backing_store.set("recurrence", n.get_enum_value(Sphericon::Generated::Models::DateRecurrence)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("field", @backing_store.get("field"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_string_value("localTime", @backing_store.get("localTime"))
          writer.write_number_value("offsetDays", @backing_store.get("offsetDays"))
          writer.write_enum_value("recurrence", @backing_store.get("recurrence"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
