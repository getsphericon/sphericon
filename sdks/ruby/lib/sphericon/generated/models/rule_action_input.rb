# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes ApplyTagActionInput, EnrollActionInput, HttpActionInput, NotifyActionInput, RecordOptOutActionInput, RemoveTagActionInput, SetFieldActionInput
      class RuleActionInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type ApplyTagActionInput
        def apply_tag_action_input
          @backing_store.get("ApplyTagActionInput")
        end

        def apply_tag_action_input=(value)
          @backing_store.set("ApplyTagActionInput", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type EnrollActionInput
        def enroll_action_input
          @backing_store.get("EnrollActionInput")
        end

        def enroll_action_input=(value)
          @backing_store.set("EnrollActionInput", value)
        end

        # Composed type representation for type HttpActionInput
        def http_action_input
          @backing_store.get("HttpActionInput")
        end

        def http_action_input=(value)
          @backing_store.set("HttpActionInput", value)
        end

        # Composed type representation for type NotifyActionInput
        def notify_action_input
          @backing_store.get("NotifyActionInput")
        end

        def notify_action_input=(value)
          @backing_store.set("NotifyActionInput", value)
        end

        # Composed type representation for type RecordOptOutActionInput
        def record_opt_out_action_input
          @backing_store.get("RecordOptOutActionInput")
        end

        def record_opt_out_action_input=(value)
          @backing_store.set("RecordOptOutActionInput", value)
        end

        # Composed type representation for type RemoveTagActionInput
        def remove_tag_action_input
          @backing_store.get("RemoveTagActionInput")
        end

        def remove_tag_action_input=(value)
          @backing_store.set("RemoveTagActionInput", value)
        end

        # Composed type representation for type SetFieldActionInput
        def set_field_action_input
          @backing_store.get("SetFieldActionInput")
        end

        def set_field_action_input=(value)
          @backing_store.set("SetFieldActionInput", value)
        end

        # Instantiates a new RuleActionInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a rule_action_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = RuleActionInput.new
          mapping_value = parse_node.get_child_node("type")&.get_string_value
          if mapping_value&.downcase == "apply_tag".downcase
            result.apply_tag_action_input = Sphericon::Generated::Models::ApplyTagActionInput.new
          elsif mapping_value&.downcase == "enroll".downcase
            result.enroll_action_input = Sphericon::Generated::Models::EnrollActionInput.new
          elsif mapping_value&.downcase == "http".downcase
            result.http_action_input = Sphericon::Generated::Models::HttpActionInput.new
          elsif mapping_value&.downcase == "notify".downcase
            result.notify_action_input = Sphericon::Generated::Models::NotifyActionInput.new
          elsif mapping_value&.downcase == "record_opt_out".downcase
            result.record_opt_out_action_input = Sphericon::Generated::Models::RecordOptOutActionInput.new
          elsif mapping_value&.downcase == "remove_tag".downcase
            result.remove_tag_action_input = Sphericon::Generated::Models::RemoveTagActionInput.new
          elsif mapping_value&.downcase == "set_field".downcase
            result.set_field_action_input = Sphericon::Generated::Models::SetFieldActionInput.new
          else
            result.apply_tag_action_input = Sphericon::Generated::Models::ApplyTagActionInput.new
            result.enroll_action_input = Sphericon::Generated::Models::EnrollActionInput.new
            result.http_action_input = Sphericon::Generated::Models::HttpActionInput.new
            result.notify_action_input = Sphericon::Generated::Models::NotifyActionInput.new
            result.record_opt_out_action_input = Sphericon::Generated::Models::RecordOptOutActionInput.new
            result.remove_tag_action_input = Sphericon::Generated::Models::RemoveTagActionInput.new
            result.set_field_action_input = Sphericon::Generated::Models::SetFieldActionInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("ApplyTagActionInput"), @backing_store.get("EnrollActionInput"), @backing_store.get("HttpActionInput"), @backing_store.get("NotifyActionInput"), @backing_store.get("RecordOptOutActionInput"), @backing_store.get("RemoveTagActionInput"), @backing_store.get("SetFieldActionInput")) if @backing_store.get("ApplyTagActionInput") || @backing_store.get("EnrollActionInput") || @backing_store.get("HttpActionInput") || @backing_store.get("NotifyActionInput") || @backing_store.get("RecordOptOutActionInput") || @backing_store.get("RemoveTagActionInput") || @backing_store.get("SetFieldActionInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("ApplyTagActionInput"), @backing_store.get("EnrollActionInput"), @backing_store.get("HttpActionInput"), @backing_store.get("NotifyActionInput"), @backing_store.get("RecordOptOutActionInput"), @backing_store.get("RemoveTagActionInput"), @backing_store.get("SetFieldActionInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
