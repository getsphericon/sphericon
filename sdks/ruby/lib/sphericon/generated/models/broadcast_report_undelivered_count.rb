# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes BroadcastReportUndeliveredCountMember1, number
      class BroadcastReportUndeliveredCount
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type BroadcastReportUndeliveredCountMember1
        def broadcast_report_undelivered_count_member1
          @backing_store.get("BroadcastReport_undeliveredCountMember1")
        end

        def broadcast_report_undelivered_count_member1=(value)
          @backing_store.set("BroadcastReport_undeliveredCountMember1", value)
        end

        # Composed type representation for type number
        def integer
          @backing_store.get("integer")
        end

        def integer=(value)
          @backing_store.set("integer", value)
        end

        # Instantiates a new BroadcastReportUndeliveredCount and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a broadcast_report_undelivered_count
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = BroadcastReportUndeliveredCount.new
          val_integer = parse_node.get_number_value
          if !val_integer.nil?
            result.integer = val_integer
          else
            result.broadcast_report_undelivered_count_member1 = Sphericon::Generated::Models::BroadcastReportUndeliveredCountMember1.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("BroadcastReport_undeliveredCountMember1")) if @backing_store.get("BroadcastReport_undeliveredCountMember1")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          if !@backing_store.get("integer").nil?
            writer.write_number_value(nil, @backing_store.get("integer"))
          else
            composed_values = [@backing_store.get("BroadcastReport_undeliveredCountMember1")].compact
            writer.write_object_value(nil, *composed_values) unless composed_values.empty?
          end
        end
      end
    end
  end
end
