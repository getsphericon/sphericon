# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes ApplyTagStep, BranchStep, EmailStep, EndStep, EnrollStep, HttpStep, NotifyStep, RecordOptOutStep, RemoveTagStep, SetFieldStep, SmsStep, SplitStep, TelegramStep, WaitForEventStep, WaitStep, WaitUntilStep
      class AutomationStep
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type ApplyTagStep
        def apply_tag_step
          @backing_store.get("ApplyTagStep")
        end

        def apply_tag_step=(value)
          @backing_store.set("ApplyTagStep", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type BranchStep
        def branch_step
          @backing_store.get("BranchStep")
        end

        def branch_step=(value)
          @backing_store.set("BranchStep", value)
        end

        # Composed type representation for type EmailStep
        def email_step
          @backing_store.get("EmailStep")
        end

        def email_step=(value)
          @backing_store.set("EmailStep", value)
        end

        # Composed type representation for type EndStep
        def end_step
          @backing_store.get("EndStep")
        end

        def end_step=(value)
          @backing_store.set("EndStep", value)
        end

        # Composed type representation for type EnrollStep
        def enroll_step
          @backing_store.get("EnrollStep")
        end

        def enroll_step=(value)
          @backing_store.set("EnrollStep", value)
        end

        # Composed type representation for type HttpStep
        def http_step
          @backing_store.get("HttpStep")
        end

        def http_step=(value)
          @backing_store.set("HttpStep", value)
        end

        # Composed type representation for type NotifyStep
        def notify_step
          @backing_store.get("NotifyStep")
        end

        def notify_step=(value)
          @backing_store.set("NotifyStep", value)
        end

        # Composed type representation for type RecordOptOutStep
        def record_opt_out_step
          @backing_store.get("RecordOptOutStep")
        end

        def record_opt_out_step=(value)
          @backing_store.set("RecordOptOutStep", value)
        end

        # Composed type representation for type RemoveTagStep
        def remove_tag_step
          @backing_store.get("RemoveTagStep")
        end

        def remove_tag_step=(value)
          @backing_store.set("RemoveTagStep", value)
        end

        # Composed type representation for type SetFieldStep
        def set_field_step
          @backing_store.get("SetFieldStep")
        end

        def set_field_step=(value)
          @backing_store.set("SetFieldStep", value)
        end

        # Composed type representation for type SmsStep
        def sms_step
          @backing_store.get("SmsStep")
        end

        def sms_step=(value)
          @backing_store.set("SmsStep", value)
        end

        # Composed type representation for type SplitStep
        def split_step
          @backing_store.get("SplitStep")
        end

        def split_step=(value)
          @backing_store.set("SplitStep", value)
        end

        # Composed type representation for type TelegramStep
        def telegram_step
          @backing_store.get("TelegramStep")
        end

        def telegram_step=(value)
          @backing_store.set("TelegramStep", value)
        end

        # Composed type representation for type WaitForEventStep
        def wait_for_event_step
          @backing_store.get("WaitForEventStep")
        end

        def wait_for_event_step=(value)
          @backing_store.set("WaitForEventStep", value)
        end

        # Composed type representation for type WaitStep
        def wait_step
          @backing_store.get("WaitStep")
        end

        def wait_step=(value)
          @backing_store.set("WaitStep", value)
        end

        # Composed type representation for type WaitUntilStep
        def wait_until_step
          @backing_store.get("WaitUntilStep")
        end

        def wait_until_step=(value)
          @backing_store.set("WaitUntilStep", value)
        end

        # Instantiates a new AutomationStep and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_step
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = AutomationStep.new
          mapping_value = parse_node.get_child_node("type")&.get_string_value
          if mapping_value&.downcase == "apply_tag".downcase
            result.apply_tag_step = Sphericon::Generated::Models::ApplyTagStep.new
          elsif mapping_value&.downcase == "branch".downcase
            result.branch_step = Sphericon::Generated::Models::BranchStep.new
          elsif mapping_value&.downcase == "email".downcase
            result.email_step = Sphericon::Generated::Models::EmailStep.new
          elsif mapping_value&.downcase == "end".downcase
            result.end_step = Sphericon::Generated::Models::EndStep.new
          elsif mapping_value&.downcase == "enroll".downcase
            result.enroll_step = Sphericon::Generated::Models::EnrollStep.new
          elsif mapping_value&.downcase == "http".downcase
            result.http_step = Sphericon::Generated::Models::HttpStep.new
          elsif mapping_value&.downcase == "notify".downcase
            result.notify_step = Sphericon::Generated::Models::NotifyStep.new
          elsif mapping_value&.downcase == "record_opt_out".downcase
            result.record_opt_out_step = Sphericon::Generated::Models::RecordOptOutStep.new
          elsif mapping_value&.downcase == "remove_tag".downcase
            result.remove_tag_step = Sphericon::Generated::Models::RemoveTagStep.new
          elsif mapping_value&.downcase == "set_field".downcase
            result.set_field_step = Sphericon::Generated::Models::SetFieldStep.new
          elsif mapping_value&.downcase == "sms".downcase
            result.sms_step = Sphericon::Generated::Models::SmsStep.new
          elsif mapping_value&.downcase == "split".downcase
            result.split_step = Sphericon::Generated::Models::SplitStep.new
          elsif mapping_value&.downcase == "telegram".downcase
            result.telegram_step = Sphericon::Generated::Models::TelegramStep.new
          elsif mapping_value&.downcase == "wait_for_event".downcase
            result.wait_for_event_step = Sphericon::Generated::Models::WaitForEventStep.new
          elsif mapping_value&.downcase == "wait".downcase
            result.wait_step = Sphericon::Generated::Models::WaitStep.new
          elsif mapping_value&.downcase == "wait_until".downcase
            result.wait_until_step = Sphericon::Generated::Models::WaitUntilStep.new
          else
            result.apply_tag_step = Sphericon::Generated::Models::ApplyTagStep.new
            result.branch_step = Sphericon::Generated::Models::BranchStep.new
            result.email_step = Sphericon::Generated::Models::EmailStep.new
            result.end_step = Sphericon::Generated::Models::EndStep.new
            result.enroll_step = Sphericon::Generated::Models::EnrollStep.new
            result.http_step = Sphericon::Generated::Models::HttpStep.new
            result.notify_step = Sphericon::Generated::Models::NotifyStep.new
            result.record_opt_out_step = Sphericon::Generated::Models::RecordOptOutStep.new
            result.remove_tag_step = Sphericon::Generated::Models::RemoveTagStep.new
            result.set_field_step = Sphericon::Generated::Models::SetFieldStep.new
            result.sms_step = Sphericon::Generated::Models::SmsStep.new
            result.split_step = Sphericon::Generated::Models::SplitStep.new
            result.telegram_step = Sphericon::Generated::Models::TelegramStep.new
            result.wait_for_event_step = Sphericon::Generated::Models::WaitForEventStep.new
            result.wait_step = Sphericon::Generated::Models::WaitStep.new
            result.wait_until_step = Sphericon::Generated::Models::WaitUntilStep.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("ApplyTagStep"), @backing_store.get("BranchStep"), @backing_store.get("EmailStep"), @backing_store.get("EndStep"), @backing_store.get("EnrollStep"), @backing_store.get("HttpStep"), @backing_store.get("NotifyStep"), @backing_store.get("RecordOptOutStep"), @backing_store.get("RemoveTagStep"), @backing_store.get("SetFieldStep"), @backing_store.get("SmsStep"), @backing_store.get("SplitStep"), @backing_store.get("TelegramStep"), @backing_store.get("WaitForEventStep"), @backing_store.get("WaitStep"), @backing_store.get("WaitUntilStep")) if @backing_store.get("ApplyTagStep") || @backing_store.get("BranchStep") || @backing_store.get("EmailStep") || @backing_store.get("EndStep") || @backing_store.get("EnrollStep") || @backing_store.get("HttpStep") || @backing_store.get("NotifyStep") || @backing_store.get("RecordOptOutStep") || @backing_store.get("RemoveTagStep") || @backing_store.get("SetFieldStep") || @backing_store.get("SmsStep") || @backing_store.get("SplitStep") || @backing_store.get("TelegramStep") || @backing_store.get("WaitForEventStep") || @backing_store.get("WaitStep") || @backing_store.get("WaitUntilStep")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("ApplyTagStep"), @backing_store.get("BranchStep"), @backing_store.get("EmailStep"), @backing_store.get("EndStep"), @backing_store.get("EnrollStep"), @backing_store.get("HttpStep"), @backing_store.get("NotifyStep"), @backing_store.get("RecordOptOutStep"), @backing_store.get("RemoveTagStep"), @backing_store.get("SetFieldStep"), @backing_store.get("SmsStep"), @backing_store.get("SplitStep"), @backing_store.get("TelegramStep"), @backing_store.get("WaitForEventStep"), @backing_store.get("WaitStep"), @backing_store.get("WaitUntilStep")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
