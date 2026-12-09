# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Wait until the next occurrence of a date the Contact holds, as a request writes it
      class WaitUntilDateInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The date the occurrences come from: the birthday, or a datetime Custom field of theWorkspace's catalogue
        def field
          @backing_store.get("field")
        end

        def field=(value)
          @backing_store.set("field", value)
        end

        # The form property
        def form
          @backing_store.get("form")
        end

        def form=(value)
          @backing_store.set("form", value)
        end

        # The time of day of each occurrence, `HH:MM`, in the Contact's time zone
        def local_time
          @backing_store.get("localTime")
        end

        def local_time=(value)
          @backing_store.set("localTime", value)
        end

        # Days before (negative) or after the date, within 365
        def offset_days
          @backing_store.get("offsetDays")
        end

        def offset_days=(value)
          @backing_store.set("offsetDays", value)
        end

        # Every year, or once; the birthday is only yearly
        def recurrence
          @backing_store.get("recurrence")
        end

        def recurrence=(value)
          @backing_store.set("recurrence", value)
        end

        # Instantiates a new WaitUntilDateInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a wait_until_date_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          WaitUntilDateInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "field" => ->(n) { @backing_store.set("field", n.get_object_value(->(pn) { Sphericon::Generated::Models::DateFieldInput.create_from_discriminator_value(pn) })) },
            "form" => ->(n) { @backing_store.set("form", n.get_enum_value(Sphericon::Generated::Models::WaitUntilDateInputForm)) },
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
          writer.write_enum_value("form", @backing_store.get("form"))
          writer.write_string_value("localTime", @backing_store.get("localTime"))
          writer.write_number_value("offsetDays", @backing_store.get("offsetDays"))
          writer.write_enum_value("recurrence", @backing_store.get("recurrence"))
        end
      end
    end
  end
end
