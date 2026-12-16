# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An Event matcher that exits an Automation Enrollment.
      class AutomationExitMatcher
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The Event action (e.g. "plan_downgraded", "contact.tagged"). Any customer action; of theemail events only opened, clicked and unsubscribed.
        def action
          @backing_store.get("action")
        end

        def action=(value)
          @backing_store.set("action", value)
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

        # For `email.unsubscribed`, require the source actually opted out of to be this Automation,its Topic, or all marketing email. The message that prompted the opt-out does not determinewhich source the Contact left. Omitted or false matches by action and filter alone.
        def covers_automation_email
          @backing_store.get("coversAutomationEmail")
        end

        def covers_automation_email=(value)
          @backing_store.set("coversAutomationEmail", value)
        end

        # The tests of the Event's own properties it must pass; absent, every Event of the actionmatches. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message's sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
        def filter
          @backing_store.get("filter")
        end

        def filter=(value)
          @backing_store.set("filter", value)
        end

        # Instantiates a new AutomationExitMatcher and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_exit_matcher
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationExitMatcher.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "action" => ->(n) { @backing_store.set("action", n.get_string_value) },
            "coversAutomationEmail" => ->(n) { @backing_store.set("coversAutomationEmail", n.get_boolean_value) },
            "filter" => ->(n) { @backing_store.set("filter", n.get_object_value(->(pn) { Sphericon::Generated::Models::EventFilter.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("action", @backing_store.get("action"))
          writer.write_boolean_value("coversAutomationEmail", @backing_store.get("coversAutomationEmail"))
          writer.write_object_value("filter", @backing_store.get("filter"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
