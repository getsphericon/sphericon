# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes ApplyTagAction, EnrollAction, HttpAction, NotifyAction, RecordOptOutAction, RemoveTagAction, SetFieldAction
      class RuleAction
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type ApplyTagAction
        def apply_tag_action
          @backing_store.get("ApplyTagAction")
        end

        def apply_tag_action=(value)
          @backing_store.set("ApplyTagAction", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type EnrollAction
        def enroll_action
          @backing_store.get("EnrollAction")
        end

        def enroll_action=(value)
          @backing_store.set("EnrollAction", value)
        end

        # Composed type representation for type HttpAction
        def http_action
          @backing_store.get("HttpAction")
        end

        def http_action=(value)
          @backing_store.set("HttpAction", value)
        end

        # Composed type representation for type NotifyAction
        def notify_action
          @backing_store.get("NotifyAction")
        end

        def notify_action=(value)
          @backing_store.set("NotifyAction", value)
        end

        # Composed type representation for type RecordOptOutAction
        def record_opt_out_action
          @backing_store.get("RecordOptOutAction")
        end

        def record_opt_out_action=(value)
          @backing_store.set("RecordOptOutAction", value)
        end

        # Composed type representation for type RemoveTagAction
        def remove_tag_action
          @backing_store.get("RemoveTagAction")
        end

        def remove_tag_action=(value)
          @backing_store.set("RemoveTagAction", value)
        end

        # Composed type representation for type SetFieldAction
        def set_field_action
          @backing_store.get("SetFieldAction")
        end

        def set_field_action=(value)
          @backing_store.set("SetFieldAction", value)
        end

        # Instantiates a new RuleAction and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a rule_action
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = RuleAction.new
          mapping_value = parse_node.get_child_node("type")&.get_string_value
          if mapping_value&.downcase == "apply_tag".downcase
            result.apply_tag_action = Sphericon::Generated::Models::ApplyTagAction.new
          elsif mapping_value&.downcase == "enroll".downcase
            result.enroll_action = Sphericon::Generated::Models::EnrollAction.new
          elsif mapping_value&.downcase == "http".downcase
            result.http_action = Sphericon::Generated::Models::HttpAction.new
          elsif mapping_value&.downcase == "notify".downcase
            result.notify_action = Sphericon::Generated::Models::NotifyAction.new
          elsif mapping_value&.downcase == "record_opt_out".downcase
            result.record_opt_out_action = Sphericon::Generated::Models::RecordOptOutAction.new
          elsif mapping_value&.downcase == "remove_tag".downcase
            result.remove_tag_action = Sphericon::Generated::Models::RemoveTagAction.new
          elsif mapping_value&.downcase == "set_field".downcase
            result.set_field_action = Sphericon::Generated::Models::SetFieldAction.new
          else
            result.apply_tag_action = Sphericon::Generated::Models::ApplyTagAction.new
            result.enroll_action = Sphericon::Generated::Models::EnrollAction.new
            result.http_action = Sphericon::Generated::Models::HttpAction.new
            result.notify_action = Sphericon::Generated::Models::NotifyAction.new
            result.record_opt_out_action = Sphericon::Generated::Models::RecordOptOutAction.new
            result.remove_tag_action = Sphericon::Generated::Models::RemoveTagAction.new
            result.set_field_action = Sphericon::Generated::Models::SetFieldAction.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("ApplyTagAction"), @backing_store.get("EnrollAction"), @backing_store.get("HttpAction"), @backing_store.get("NotifyAction"), @backing_store.get("RecordOptOutAction"), @backing_store.get("RemoveTagAction"), @backing_store.get("SetFieldAction")) if @backing_store.get("ApplyTagAction") || @backing_store.get("EnrollAction") || @backing_store.get("HttpAction") || @backing_store.get("NotifyAction") || @backing_store.get("RecordOptOutAction") || @backing_store.get("RemoveTagAction") || @backing_store.get("SetFieldAction")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("ApplyTagAction"), @backing_store.get("EnrollAction"), @backing_store.get("HttpAction"), @backing_store.get("NotifyAction"), @backing_store.get("RecordOptOutAction"), @backing_store.get("RemoveTagAction"), @backing_store.get("SetFieldAction")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
