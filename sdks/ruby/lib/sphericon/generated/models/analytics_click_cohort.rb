# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
      class AnalyticsClickCohort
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

        # Clicked ÷ tracked (0–1)
        def click_rate
          @backing_store.get("clickRate")
        end

        def click_rate=(value)
          @backing_store.set("clickRate", value)
        end

        # Tracked messages a person clicked, each once
        def clicked
          @backing_store.get("clicked")
        end

        def clicked=(value)
          @backing_store.set("clicked", value)
        end

        # Tracked messages: the denominator of the click rate and, on email, of the open rate
        def tracked
          @backing_store.get("tracked")
        end

        def tracked=(value)
          @backing_store.set("tracked", value)
        end

        # Broadcast and Automation messages with no tracking, in no rate
        def untracked
          @backing_store.get("untracked")
        end

        def untracked=(value)
          @backing_store.set("untracked", value)
        end

        # Instantiates a new AnalyticsClickCohort and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a analytics_click_cohort
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AnalyticsClickCohort.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "clickRate" => ->(n) { @backing_store.set("clickRate", n.get_float_value) },
            "clicked" => ->(n) { @backing_store.set("clicked", n.get_number_value) },
            "tracked" => ->(n) { @backing_store.set("tracked", n.get_number_value) },
            "untracked" => ->(n) { @backing_store.set("untracked", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_float_value("clickRate", @backing_store.get("clickRate"))
          writer.write_number_value("clicked", @backing_store.get("clicked"))
          writer.write_number_value("tracked", @backing_store.get("tracked"))
          writer.write_number_value("untracked", @backing_store.get("untracked"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
