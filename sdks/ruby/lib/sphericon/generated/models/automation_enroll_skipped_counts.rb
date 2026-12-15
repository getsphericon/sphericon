# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # How many entries an Enroll step skipped, by reason. They are the entry checks' reasons, in their order, `inactiveTarget`, the target being inactive or archived, and `dateTrigger`, the target's live version having a date Trigger: no check is made then, and nothing is recorded in the target.
      class AutomationEnrollSkippedCounts
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The Contact had an active Enrollment in the target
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

        # The Contact's previous Enrollment in the target began sooner than its cooldown
        def cooldown
          @backing_store.get("cooldown")
        end

        def cooldown=(value)
          @backing_store.set("cooldown", value)
        end

        # The enrolling Enrollment's chain already passed through the target
        def cycle
          @backing_store.get("cycle")
        end

        def cycle=(value)
          @backing_store.set("cycle", value)
        end

        # The target's live version has a date Trigger, which only its occurrences enroll into, so no entry check was made
        def date_trigger
          @backing_store.get("dateTrigger")
        end

        def date_trigger=(value)
          @backing_store.set("dateTrigger", value)
        end

        # The Contact had 10 active Enrollments in the keyed target, or 10 begun in a day
        def enrollment_ceiling
          @backing_store.get("enrollmentCeiling")
        end

        def enrollment_ceiling=(value)
          @backing_store.set("enrollmentCeiling", value)
        end

        # The target was inactive or archived, so no entry check was made
        def inactive_target
          @backing_store.get("inactiveTarget")
        end

        def inactive_target=(value)
          @backing_store.set("inactiveTarget", value)
        end

        # The entry was refused as no key: the Event copied lacks the property the target's Enrollment key names
        def no_enrollment_key
          @backing_store.get("noEnrollmentKey")
        end

        def no_enrollment_key=(value)
          @backing_store.set("noEnrollmentKey", value)
        end

        # The Contact had been enrolled in the target before, under its `once` Entry policy
        def once
          @backing_store.get("once")
        end

        def once=(value)
          @backing_store.set("once", value)
        end

        # Instantiates a new AutomationEnrollSkippedCounts and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_enroll_skipped_counts
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationEnrollSkippedCounts.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "activeEnrollment" => ->(n) { @backing_store.set("activeEnrollment", n.get_number_value) },
            "cooldown" => ->(n) { @backing_store.set("cooldown", n.get_number_value) },
            "cycle" => ->(n) { @backing_store.set("cycle", n.get_number_value) },
            "dateTrigger" => ->(n) { @backing_store.set("dateTrigger", n.get_number_value) },
            "enrollmentCeiling" => ->(n) { @backing_store.set("enrollmentCeiling", n.get_number_value) },
            "inactiveTarget" => ->(n) { @backing_store.set("inactiveTarget", n.get_number_value) },
            "noEnrollmentKey" => ->(n) { @backing_store.set("noEnrollmentKey", n.get_number_value) },
            "once" => ->(n) { @backing_store.set("once", n.get_number_value) }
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
          writer.write_number_value("dateTrigger", @backing_store.get("dateTrigger"))
          writer.write_number_value("enrollmentCeiling", @backing_store.get("enrollmentCeiling"))
          writer.write_number_value("inactiveTarget", @backing_store.get("inactiveTarget"))
          writer.write_number_value("noEnrollmentKey", @backing_store.get("noEnrollmentKey"))
          writer.write_number_value("once", @backing_store.get("once"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
