# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The enrollments that went on at once from one Wait until on a date instead of waiting, by why:read from what each kept when it reached the Step, counted on the moment it left it
      class AutomationWaitUntilFigures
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

        # Its moment lay more than 366 days ahead, such as a yearly date whose value is itself in thefuture
        def beyond_bound
          @backing_store.get("beyondBound")
        end

        def beyond_bound=(value)
          @backing_store.set("beyondBound", value)
        end

        # The contact held no date in the field, or a value that is no date
        def no_date
          @backing_store.get("noDate")
        end

        def no_date=(value)
          @backing_store.set("noDate", value)
        end

        # Its moment had passed: a once date before the arrival
        def past
          @backing_store.get("past")
        end

        def past=(value)
          @backing_store.set("past", value)
        end

        # The Wait until's Step id, the same in every version
        def step_id
          @backing_store.get("stepId")
        end

        def step_id=(value)
          @backing_store.set("stepId", value)
        end

        # Instantiates a new AutomationWaitUntilFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_wait_until_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationWaitUntilFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "beyondBound" => ->(n) { @backing_store.set("beyondBound", n.get_number_value) },
            "noDate" => ->(n) { @backing_store.set("noDate", n.get_number_value) },
            "past" => ->(n) { @backing_store.set("past", n.get_number_value) },
            "stepId" => ->(n) { @backing_store.set("stepId", n.get_guid_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("beyondBound", @backing_store.get("beyondBound"))
          writer.write_number_value("noDate", @backing_store.get("noDate"))
          writer.write_number_value("past", @backing_store.get("past"))
          writer.write_guid_value("stepId", @backing_store.get("stepId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
