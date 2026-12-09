# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Distinct tracked messages opened by a machine; null only on a Channel that does not report opens
      class BroadcastReportMachineOpenedCount < Sphericon::Generated::Models::OpenCount
        include MicrosoftKiotaAbstractions::Parsable

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a broadcast_report_machine_opened_count
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BroadcastReportMachineOpenedCount.new
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          super
        end
      end
    end
  end
end
