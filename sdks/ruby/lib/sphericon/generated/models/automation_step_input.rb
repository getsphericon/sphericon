# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes ApplyTagStepInput, BranchStepInput, EmailStepInput, EndStepInput, EnrollStepInput, HttpStepInput, NotifyStepInput, RecordOptOutStepInput, RemoveTagStepInput, SetFieldStepInput, SmsStepInput, SplitStepInput, TelegramStepInput, WaitForEventStepInput, WaitStepInput, WaitUntilStepInput
      class AutomationStepInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type ApplyTagStepInput
        def apply_tag_step_input
          @backing_store.get("ApplyTagStepInput")
        end

        def apply_tag_step_input=(value)
          @backing_store.set("ApplyTagStepInput", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type BranchStepInput
        def branch_step_input
          @backing_store.get("BranchStepInput")
        end

        def branch_step_input=(value)
          @backing_store.set("BranchStepInput", value)
        end

        # Composed type representation for type EmailStepInput
        def email_step_input
          @backing_store.get("EmailStepInput")
        end

        def email_step_input=(value)
          @backing_store.set("EmailStepInput", value)
        end

        # Composed type representation for type EndStepInput
        def end_step_input
          @backing_store.get("EndStepInput")
        end

        def end_step_input=(value)
          @backing_store.set("EndStepInput", value)
        end

        # Composed type representation for type EnrollStepInput
        def enroll_step_input
          @backing_store.get("EnrollStepInput")
        end

        def enroll_step_input=(value)
          @backing_store.set("EnrollStepInput", value)
        end

        # Composed type representation for type HttpStepInput
        def http_step_input
          @backing_store.get("HttpStepInput")
        end

        def http_step_input=(value)
          @backing_store.set("HttpStepInput", value)
        end

        # Composed type representation for type NotifyStepInput
        def notify_step_input
          @backing_store.get("NotifyStepInput")
        end

        def notify_step_input=(value)
          @backing_store.set("NotifyStepInput", value)
        end

        # Composed type representation for type RecordOptOutStepInput
        def record_opt_out_step_input
          @backing_store.get("RecordOptOutStepInput")
        end

        def record_opt_out_step_input=(value)
          @backing_store.set("RecordOptOutStepInput", value)
        end

        # Composed type representation for type RemoveTagStepInput
        def remove_tag_step_input
          @backing_store.get("RemoveTagStepInput")
        end

        def remove_tag_step_input=(value)
          @backing_store.set("RemoveTagStepInput", value)
        end

        # Composed type representation for type SetFieldStepInput
        def set_field_step_input
          @backing_store.get("SetFieldStepInput")
        end

        def set_field_step_input=(value)
          @backing_store.set("SetFieldStepInput", value)
        end

        # Composed type representation for type SmsStepInput
        def sms_step_input
          @backing_store.get("SmsStepInput")
        end

        def sms_step_input=(value)
          @backing_store.set("SmsStepInput", value)
        end

        # Composed type representation for type SplitStepInput
        def split_step_input
          @backing_store.get("SplitStepInput")
        end

        def split_step_input=(value)
          @backing_store.set("SplitStepInput", value)
        end

        # Composed type representation for type TelegramStepInput
        def telegram_step_input
          @backing_store.get("TelegramStepInput")
        end

        def telegram_step_input=(value)
          @backing_store.set("TelegramStepInput", value)
        end

        # Composed type representation for type WaitForEventStepInput
        def wait_for_event_step_input
          @backing_store.get("WaitForEventStepInput")
        end

        def wait_for_event_step_input=(value)
          @backing_store.set("WaitForEventStepInput", value)
        end

        # Composed type representation for type WaitStepInput
        def wait_step_input
          @backing_store.get("WaitStepInput")
        end

        def wait_step_input=(value)
          @backing_store.set("WaitStepInput", value)
        end

        # Composed type representation for type WaitUntilStepInput
        def wait_until_step_input
          @backing_store.get("WaitUntilStepInput")
        end

        def wait_until_step_input=(value)
          @backing_store.set("WaitUntilStepInput", value)
        end

        # Instantiates a new AutomationStepInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_step_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = AutomationStepInput.new
          mapping_value = parse_node.get_child_node("type")&.get_string_value
          if mapping_value&.downcase == "apply_tag".downcase
            result.apply_tag_step_input = Sphericon::Generated::Models::ApplyTagStepInput.new
          elsif mapping_value&.downcase == "branch".downcase
            result.branch_step_input = Sphericon::Generated::Models::BranchStepInput.new
          elsif mapping_value&.downcase == "email".downcase
            result.email_step_input = Sphericon::Generated::Models::EmailStepInput.new
          elsif mapping_value&.downcase == "end".downcase
            result.end_step_input = Sphericon::Generated::Models::EndStepInput.new
          elsif mapping_value&.downcase == "enroll".downcase
            result.enroll_step_input = Sphericon::Generated::Models::EnrollStepInput.new
          elsif mapping_value&.downcase == "http".downcase
            result.http_step_input = Sphericon::Generated::Models::HttpStepInput.new
          elsif mapping_value&.downcase == "notify".downcase
            result.notify_step_input = Sphericon::Generated::Models::NotifyStepInput.new
          elsif mapping_value&.downcase == "record_opt_out".downcase
            result.record_opt_out_step_input = Sphericon::Generated::Models::RecordOptOutStepInput.new
          elsif mapping_value&.downcase == "remove_tag".downcase
            result.remove_tag_step_input = Sphericon::Generated::Models::RemoveTagStepInput.new
          elsif mapping_value&.downcase == "set_field".downcase
            result.set_field_step_input = Sphericon::Generated::Models::SetFieldStepInput.new
          elsif mapping_value&.downcase == "sms".downcase
            result.sms_step_input = Sphericon::Generated::Models::SmsStepInput.new
          elsif mapping_value&.downcase == "split".downcase
            result.split_step_input = Sphericon::Generated::Models::SplitStepInput.new
          elsif mapping_value&.downcase == "telegram".downcase
            result.telegram_step_input = Sphericon::Generated::Models::TelegramStepInput.new
          elsif mapping_value&.downcase == "wait_for_event".downcase
            result.wait_for_event_step_input = Sphericon::Generated::Models::WaitForEventStepInput.new
          elsif mapping_value&.downcase == "wait".downcase
            result.wait_step_input = Sphericon::Generated::Models::WaitStepInput.new
          elsif mapping_value&.downcase == "wait_until".downcase
            result.wait_until_step_input = Sphericon::Generated::Models::WaitUntilStepInput.new
          else
            result.apply_tag_step_input = Sphericon::Generated::Models::ApplyTagStepInput.new
            result.branch_step_input = Sphericon::Generated::Models::BranchStepInput.new
            result.email_step_input = Sphericon::Generated::Models::EmailStepInput.new
            result.end_step_input = Sphericon::Generated::Models::EndStepInput.new
            result.enroll_step_input = Sphericon::Generated::Models::EnrollStepInput.new
            result.http_step_input = Sphericon::Generated::Models::HttpStepInput.new
            result.notify_step_input = Sphericon::Generated::Models::NotifyStepInput.new
            result.record_opt_out_step_input = Sphericon::Generated::Models::RecordOptOutStepInput.new
            result.remove_tag_step_input = Sphericon::Generated::Models::RemoveTagStepInput.new
            result.set_field_step_input = Sphericon::Generated::Models::SetFieldStepInput.new
            result.sms_step_input = Sphericon::Generated::Models::SmsStepInput.new
            result.split_step_input = Sphericon::Generated::Models::SplitStepInput.new
            result.telegram_step_input = Sphericon::Generated::Models::TelegramStepInput.new
            result.wait_for_event_step_input = Sphericon::Generated::Models::WaitForEventStepInput.new
            result.wait_step_input = Sphericon::Generated::Models::WaitStepInput.new
            result.wait_until_step_input = Sphericon::Generated::Models::WaitUntilStepInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("ApplyTagStepInput"), @backing_store.get("BranchStepInput"), @backing_store.get("EmailStepInput"), @backing_store.get("EndStepInput"), @backing_store.get("EnrollStepInput"), @backing_store.get("HttpStepInput"), @backing_store.get("NotifyStepInput"), @backing_store.get("RecordOptOutStepInput"), @backing_store.get("RemoveTagStepInput"), @backing_store.get("SetFieldStepInput"), @backing_store.get("SmsStepInput"), @backing_store.get("SplitStepInput"), @backing_store.get("TelegramStepInput"), @backing_store.get("WaitForEventStepInput"), @backing_store.get("WaitStepInput"), @backing_store.get("WaitUntilStepInput")) if @backing_store.get("ApplyTagStepInput") || @backing_store.get("BranchStepInput") || @backing_store.get("EmailStepInput") || @backing_store.get("EndStepInput") || @backing_store.get("EnrollStepInput") || @backing_store.get("HttpStepInput") || @backing_store.get("NotifyStepInput") || @backing_store.get("RecordOptOutStepInput") || @backing_store.get("RemoveTagStepInput") || @backing_store.get("SetFieldStepInput") || @backing_store.get("SmsStepInput") || @backing_store.get("SplitStepInput") || @backing_store.get("TelegramStepInput") || @backing_store.get("WaitForEventStepInput") || @backing_store.get("WaitStepInput") || @backing_store.get("WaitUntilStepInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("ApplyTagStepInput"), @backing_store.get("BranchStepInput"), @backing_store.get("EmailStepInput"), @backing_store.get("EndStepInput"), @backing_store.get("EnrollStepInput"), @backing_store.get("HttpStepInput"), @backing_store.get("NotifyStepInput"), @backing_store.get("RecordOptOutStepInput"), @backing_store.get("RemoveTagStepInput"), @backing_store.get("SetFieldStepInput"), @backing_store.get("SmsStepInput"), @backing_store.get("SplitStepInput"), @backing_store.get("TelegramStepInput"), @backing_store.get("WaitForEventStepInput"), @backing_store.get("WaitStepInput"), @backing_store.get("WaitUntilStepInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
