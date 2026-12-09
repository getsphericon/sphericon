# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One execution of a Rule for one Event, with what each Action did. Erased with the Contact.
      class RuleFiringResource
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The Trigger event: the action of the Event that fired the Rule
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

        # When the last Action finished; absent while Actions are still to run
        def completed_at
          @backing_store.get("completedAt")
        end

        def completed_at=(value)
          @backing_store.set("completedAt", value)
        end

        # The Contact the Event was for
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # When the Rule fired
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # The Event's source id: the same Event delivered twice fires a Rule once
        def event_source_id
          @backing_store.get("eventSourceId")
        end

        def event_source_id=(value)
          @backing_store.set("eventSourceId", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # One result per Action run so far, in the Rule's order
        def results
          @backing_store.get("results")
        end

        def results=(value)
          @backing_store.set("results", value)
        end

        # The Rule that fired
        def rule_id
          @backing_store.get("ruleId")
        end

        def rule_id=(value)
          @backing_store.set("ruleId", value)
        end

        # Instantiates a new RuleFiringResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a rule_firing_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          RuleFiringResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "action" => ->(n) { @backing_store.set("action", n.get_string_value) },
            "completedAt" => ->(n) { @backing_store.set("completedAt", n.get_date_time_value) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_string_value) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "eventSourceId" => ->(n) { @backing_store.set("eventSourceId", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "results" => ->(n) { @backing_store.set("results", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::RuleActionResult.create_from_discriminator_value(pn) })) },
            "ruleId" => ->(n) { @backing_store.set("ruleId", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("action", @backing_store.get("action"))
          writer.write_date_time_value("completedAt", @backing_store.get("completedAt"))
          writer.write_string_value("contactId", @backing_store.get("contactId"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_string_value("eventSourceId", @backing_store.get("eventSourceId"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_collection_of_object_values("results", @backing_store.get("results"))
          writer.write_string_value("ruleId", @backing_store.get("ruleId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
