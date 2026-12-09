# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The message whose link or button the person used; null for an opt-out recorded by hand or imported, made another way, or whose message is no longer named
      class StandingOptOutMessage < Sphericon::Generated::Models::OptOutMessage
        include MicrosoftKiotaAbstractions::Parsable

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a standing_opt_out_message
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          StandingOptOutMessage.new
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
