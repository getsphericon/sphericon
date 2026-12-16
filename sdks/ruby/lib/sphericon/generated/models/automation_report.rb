# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An automation's engagement figures over its whole history and its results over a period
      class AutomationReport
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

        # Messages the provider reported bounced, read from the delivery result stamped on each message
        def bounced
          @backing_store.get("bounced")
        end

        def bounced=(value)
          @backing_store.set("bounced", value)
        end

        # Messages that went through a Test inbox: captured, not delivered; they count as delivered too
        def captured
          @backing_store.get("captured")
        end

        def captured=(value)
          @backing_store.set("captured", value)
        end

        # Clicks recorded on the automation's emails, every click counted
        def clicks
          @backing_store.get("clicks")
        end

        def clicks=(value)
          @backing_store.set("clicks", value)
        end

        # Messages a recipient complained about, read from the delivery result stamped on each message
        def complained
          @backing_store.get("complained")
        end

        def complained=(value)
          @backing_store.set("complained", value)
        end

        # Messages the provider reported delivered, read from the delivery result stamped on each message
        def delivered
          @backing_store.get("delivered")
        end

        def delivered=(value)
          @backing_store.set("delivered", value)
        end

        # Each Enroll step by its Step id, summed over every version that had it: the Enrollments itmade and the entries it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Enroll step anyEnrollment left in the period.
        def enroll_steps
          @backing_store.get("enrollSteps")
        end

        def enroll_steps=(value)
          @backing_store.set("enrollSteps", value)
        end

        # One entry per clicked link, most clicked first
        def links
          @backing_store.get("links")
        end

        def links=(value)
          @backing_store.set("links", value)
        end

        # Machine opens recorded on the automation's emails, every open counted
        def machine_opens
          @backing_store.get("machineOpens")
        end

        def machine_opens=(value)
          @backing_store.set("machineOpens", value)
        end

        # Each Notify step by its Step id, summed over every version that had it: the Enrollments whoseNotice it queued and those it skipped, by reason, counted in the current period on the momentthe Enrollment left the Step (ADR 0125). In Step id order: one entry per Notify step anyEnrollment left in the period.
        def notify_steps
          @backing_store.get("notifySteps")
        end

        def notify_steps=(value)
          @backing_store.set("notifySteps", value)
        end

        # Human opens recorded on the automation's emails, every open counted
        def opens
          @backing_store.get("opens")
        end

        def opens=(value)
          @backing_store.set("opens", value)
        end

        # Each Record opt-out step by its Step id, summed over every version that had it: the Enrollmentswhose Contact it opted out, or found opted out already, and those it skipped, by reason,counted in the current period on the moment the Enrollment left the Step (ADR 0277). In Step idorder: one entry per Record opt-out step any Enrollment left in the period.
        def opt_out_steps
          @backing_store.get("optOutSteps")
        end

        def opt_out_steps=(value)
          @backing_store.set("optOutSteps", value)
        end

        # Each path of a Branch (its unknown path included), of a Split and of a Wait for event by itsfork's Step id and its own id: the enrollments that took it and how many of them reached thegoal, over the automation's whole history, each summed over every version that had the path.Sorted by the newest of those versions, then by the fork's place there and the path's place inthe fork: one entry per path an enrollment took, so a path none took has none
        def paths
          @backing_store.get("paths")
        end

        def paths=(value)
          @backing_store.set("paths", value)
        end

        # What the automation's enrollments did over the chosen period and the period before it
        def results
          @backing_store.get("results")
        end

        def results=(value)
          @backing_store.set("results", value)
        end

        # Orders credited to the automation and their net revenue, over its whole history (ADR 0064)
        def revenue
          @backing_store.get("revenue")
        end

        def revenue=(value)
          @backing_store.set("revenue", value)
        end

        # The automation's attributed revenue over its tracked messages on every channel, over its whole history (ADR 0191); untracked messages excluded, not revenue per Contact
        def revenue_per_recipient
          @backing_store.get("revenuePerRecipient")
        end

        def revenue_per_recipient=(value)
          @backing_store.set("revenuePerRecipient", value)
        end

        # Each Set field step by its Step id, summed over every version that had it: the Enrollments itwrote for and those it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Set field step anyEnrollment left in the period.
        def set_field_steps
          @backing_store.get("setFieldSteps")
        end

        def set_field_steps=(value)
          @backing_store.set("setFieldSteps", value)
        end

        # Each Split of the version read (the `version` query, the live one by default): its paths'figures over that version's enrollments and each path other than the first, the control,against the control (ADR 0192). Publishing a new version starts the comparison again, so anearlier version is read by its number. Empty for a version with no Split
        def splits
          @backing_store.get("splits")
        end

        def splits=(value)
          @backing_store.set("splits", value)
        end

        # The send Steps' messages by Step id, each summed over every version that had the Step andsorted by the newest of those versions, then by its place there: one entry per Step any of theautomation's messages was sent from or an active enrollment's send waits at now
        def steps
          @backing_store.get("steps")
        end

        def steps=(value)
          @backing_store.set("steps", value)
        end

        # The unsubscribes recorded through the automation on each Channel, over its whole history: its`<channel>.unsubscribed` Events. An Erasure clears the automation from an erased Contact'sEvents, so their unsubscribes no longer count here
        def unsubscribed
          @backing_store.get("unsubscribed")
        end

        def unsubscribed=(value)
          @backing_store.set("unsubscribed", value)
        end

        # The send Steps' messages by version and Step id, in version order and, within a version, inits Step order
        def version_steps
          @backing_store.get("versionSteps")
        end

        def version_steps=(value)
          @backing_store.set("versionSteps", value)
        end

        # Each Wait until by its Step id, summed over every version that had it: the enrollments thatleft it in the current period without waiting, because its date had no moment ahead within 366days (ADR 0126). In Step id order: one entry per Wait until any enrollment left so, so one thatevery enrollment waited on has none
        def wait_until_steps
          @backing_store.get("waitUntilSteps")
        end

        def wait_until_steps=(value)
          @backing_store.set("waitUntilSteps", value)
        end

        # Instantiates a new AutomationReport and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_report
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationReport.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "bounced" => ->(n) { @backing_store.set("bounced", n.get_number_value) },
            "captured" => ->(n) { @backing_store.set("captured", n.get_number_value) },
            "clicks" => ->(n) { @backing_store.set("clicks", n.get_number_value) },
            "complained" => ->(n) { @backing_store.set("complained", n.get_number_value) },
            "delivered" => ->(n) { @backing_store.set("delivered", n.get_number_value) },
            "enrollSteps" => ->(n) { @backing_store.set("enrollSteps", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationEnrollFigures.create_from_discriminator_value(pn) })) },
            "links" => ->(n) { @backing_store.set("links", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::LinkClicks.create_from_discriminator_value(pn) })) },
            "machineOpens" => ->(n) { @backing_store.set("machineOpens", n.get_object_value(->(pn) { Sphericon::Generated::Models::OpenCount.create_from_discriminator_value(pn) })) },
            "notifySteps" => ->(n) { @backing_store.set("notifySteps", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationNotifyFigures.create_from_discriminator_value(pn) })) },
            "opens" => ->(n) { @backing_store.set("opens", n.get_object_value(->(pn) { Sphericon::Generated::Models::OpenCount.create_from_discriminator_value(pn) })) },
            "optOutSteps" => ->(n) { @backing_store.set("optOutSteps", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationOptOutFigures.create_from_discriminator_value(pn) })) },
            "paths" => ->(n) { @backing_store.set("paths", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationPathFigures.create_from_discriminator_value(pn) })) },
            "results" => ->(n) { @backing_store.set("results", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationResults.create_from_discriminator_value(pn) })) },
            "revenue" => ->(n) { @backing_store.set("revenue", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageRevenue.create_from_discriminator_value(pn) })) },
            "revenuePerRecipient" => ->(n) { @backing_store.set("revenuePerRecipient", n.get_object_value(->(pn) { Sphericon::Generated::Models::RevenuePerRecipient.create_from_discriminator_value(pn) })) },
            "setFieldSteps" => ->(n) { @backing_store.set("setFieldSteps", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationSetFieldFigures.create_from_discriminator_value(pn) })) },
            "splits" => ->(n) { @backing_store.set("splits", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationSplitFigures.create_from_discriminator_value(pn) })) },
            "steps" => ->(n) { @backing_store.set("steps", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationStepFigures.create_from_discriminator_value(pn) })) },
            "unsubscribed" => ->(n) { @backing_store.set("unsubscribed", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationUnsubscribed.create_from_discriminator_value(pn) })) },
            "versionSteps" => ->(n) { @backing_store.set("versionSteps", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationVersionStepFigures.create_from_discriminator_value(pn) })) },
            "waitUntilSteps" => ->(n) { @backing_store.set("waitUntilSteps", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationWaitUntilFigures.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("bounced", @backing_store.get("bounced"))
          writer.write_number_value("captured", @backing_store.get("captured"))
          writer.write_number_value("clicks", @backing_store.get("clicks"))
          writer.write_number_value("complained", @backing_store.get("complained"))
          writer.write_number_value("delivered", @backing_store.get("delivered"))
          writer.write_collection_of_object_values("enrollSteps", @backing_store.get("enrollSteps"))
          writer.write_collection_of_object_values("links", @backing_store.get("links"))
          writer.write_object_value("machineOpens", @backing_store.get("machineOpens"))
          writer.write_collection_of_object_values("notifySteps", @backing_store.get("notifySteps"))
          writer.write_object_value("opens", @backing_store.get("opens"))
          writer.write_collection_of_object_values("optOutSteps", @backing_store.get("optOutSteps"))
          writer.write_collection_of_object_values("paths", @backing_store.get("paths"))
          writer.write_object_value("results", @backing_store.get("results"))
          writer.write_object_value("revenue", @backing_store.get("revenue"))
          writer.write_object_value("revenuePerRecipient", @backing_store.get("revenuePerRecipient"))
          writer.write_collection_of_object_values("setFieldSteps", @backing_store.get("setFieldSteps"))
          writer.write_collection_of_object_values("splits", @backing_store.get("splits"))
          writer.write_collection_of_object_values("steps", @backing_store.get("steps"))
          writer.write_object_value("unsubscribed", @backing_store.get("unsubscribed"))
          writer.write_collection_of_object_values("versionSteps", @backing_store.get("versionSteps"))
          writer.write_collection_of_object_values("waitUntilSteps", @backing_store.get("waitUntilSteps"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
