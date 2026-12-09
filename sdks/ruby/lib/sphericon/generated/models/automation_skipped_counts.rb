# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # How many entries into an automation were skipped, by reason
      class AutomationSkippedCounts
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Entries whose Event occurred while an enrollment of the contact was active
        def active_enrollment
          @backing_store.get("activeEnrollment")
        end

        def active_enrollment=(value)
          @backing_store.set("activeEnrollment", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Entries sooner after the beginning of the contact's previous enrollment than the cooldown
        def cooldown
          @backing_store.get("cooldown")
        end

        def cooldown=(value)
          @backing_store.set("cooldown", value)
        end

        # Entries caused by a chain of events that already passed through the automation
        def cycle
          @backing_store.get("cycle")
        end

        def cycle=(value)
          @backing_store.set("cycle", value)
        end

        # Entries of a contact that had 10 active enrollments in the keyed automation, or 10 begun in aday
        def enrollment_ceiling
          @backing_store.get("enrollmentCeiling")
        end

        def enrollment_ceiling=(value)
          @backing_store.set("enrollmentCeiling", value)
        end

        # Occurrences of a date Trigger (ADR 0126) the scheduler reached 24 hours late or more whiletheir date was already set at their moment, which enroll no one; a date set after itsoccurrence counts nothing
        def missed
          @backing_store.get("missed")
        end

        def missed=(value)
          @backing_store.set("missed", value)
        end

        # Entries whose Event lacked the property the automation's Enrollment key names
        def no_enrollment_key
          @backing_store.get("noEnrollmentKey")
        end

        def no_enrollment_key=(value)
          @backing_store.set("noEnrollmentKey", value)
        end

        # Entries of a contact enrolled in the automation before, which enrolls a contact once
        def once
          @backing_store.get("once")
        end

        def once=(value)
          @backing_store.set("once", value)
        end

        # Occurrences of a date Trigger whose date was set through an Agent connection without mcp:send, whichenroll no one while it stays so; a later write of another value without the mark may still enroll the sameoccurrence within 24 hours, which then counts as entered too
        def send_locked
          @backing_store.get("sendLocked")
        end

        def send_locked=(value)
          @backing_store.set("sendLocked", value)
        end

        # Instantiates a new AutomationSkippedCounts and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_skipped_counts
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationSkippedCounts.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "activeEnrollment" => ->(n) { @backing_store.set("activeEnrollment", n.get_number_value) },
            "cooldown" => ->(n) { @backing_store.set("cooldown", n.get_number_value) },
            "cycle" => ->(n) { @backing_store.set("cycle", n.get_number_value) },
            "enrollmentCeiling" => ->(n) { @backing_store.set("enrollmentCeiling", n.get_number_value) },
            "missed" => ->(n) { @backing_store.set("missed", n.get_number_value) },
            "noEnrollmentKey" => ->(n) { @backing_store.set("noEnrollmentKey", n.get_number_value) },
            "once" => ->(n) { @backing_store.set("once", n.get_number_value) },
            "sendLocked" => ->(n) { @backing_store.set("sendLocked", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("activeEnrollment", @backing_store.get("activeEnrollment"))
          writer.write_number_value("cooldown", @backing_store.get("cooldown"))
          writer.write_number_value("cycle", @backing_store.get("cycle"))
          writer.write_number_value("enrollmentCeiling", @backing_store.get("enrollmentCeiling"))
          writer.write_number_value("missed", @backing_store.get("missed"))
          writer.write_number_value("noEnrollmentKey", @backing_store.get("noEnrollmentKey"))
          writer.write_number_value("once", @backing_store.get("once"))
          writer.write_number_value("sendLocked", @backing_store.get("sendLocked"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
