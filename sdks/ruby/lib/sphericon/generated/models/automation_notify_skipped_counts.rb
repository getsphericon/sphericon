# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # How many times a Notify step was skipped, by reason
      class AutomationNotifySkippedCounts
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

        # Every Member the Step names had left the Workspace
        def no_members
          @backing_store.get("noMembers")
        end

        def no_members=(value)
          @backing_store.set("noMembers", value)
        end

        # The Instance has no outbound mail, so no System sender
        def no_system_sender
          @backing_store.get("noSystemSender")
        end

        def no_system_sender=(value)
          @backing_store.set("noSystemSender", value)
        end

        # The Workspace's hourly cap of Notices was reached
        def notify_cap
          @backing_store.get("notifyCap")
        end

        def notify_cap=(value)
          @backing_store.set("notifyCap", value)
        end

        # The text could not be rendered with the Contact's data
        def render_failed
          @backing_store.get("renderFailed")
        end

        def render_failed=(value)
          @backing_store.set("renderFailed", value)
        end

        # Instantiates a new AutomationNotifySkippedCounts and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_notify_skipped_counts
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationNotifySkippedCounts.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "noMembers" => ->(n) { @backing_store.set("noMembers", n.get_number_value) },
            "noSystemSender" => ->(n) { @backing_store.set("noSystemSender", n.get_number_value) },
            "notifyCap" => ->(n) { @backing_store.set("notifyCap", n.get_number_value) },
            "renderFailed" => ->(n) { @backing_store.set("renderFailed", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("noMembers", @backing_store.get("noMembers"))
          writer.write_number_value("noSystemSender", @backing_store.get("noSystemSender"))
          writer.write_number_value("notifyCap", @backing_store.get("notifyCap"))
          writer.write_number_value("renderFailed", @backing_store.get("renderFailed"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
