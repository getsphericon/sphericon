# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Unique opens ÷ tracked messages sent (0-1); null on a Channel that reports no opens
      class BroadcastReportOpenRate < Sphericon::Generated::Models::OpenRate
        include MicrosoftKiotaAbstractions::Parsable

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a broadcast_report_open_rate
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BroadcastReportOpenRate.new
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
