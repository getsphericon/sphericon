# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # An available System action that can fire a Rule on at least one Channel.
      RuleTriggerAction = {
        Onsite_formClicked: "onsite_form.clicked",
        Onsite_formSubmitted: "onsite_form.submitted",
        ContactCreated: "contact.created",
        MessageClicked: "message.clicked",
        MessageDelivered: "message.delivered",
        MessageUndelivered: "message.undelivered",
        EmailOpened: "email.opened",
        EmailUnsubscribed: "email.unsubscribed",
        EmailConfirmed: "email.confirmed",
        ContactTagged: "contact.tagged",
        ContactUntagged: "contact.untagged",
        ContactField_changed: "contact.field_changed",
        AutomationEnrolled: "automation.enrolled",
        AutomationCompleted: "automation.completed",
        AutomationGoal_reached: "automation.goal_reached",
        AutomationExited: "automation.exited",
        TelegramBound: "telegram.bound",
        TelegramUnbound: "telegram.unbound",
        TelegramReceived: "telegram.received",
        TelegramUnsubscribed: "telegram.unsubscribed",
        TelegramResubscribed: "telegram.resubscribed",
        SmsReceived: "sms.received",
        SmsConfirmed: "sms.confirmed",
        SmsUnsubscribed: "sms.unsubscribed",
        EmailEngagement_tracking_granted: "email.engagement_tracking_granted",
        EmailEngagement_tracking_denied: "email.engagement_tracking_denied",
        SmsEngagement_tracking_granted: "sms.engagement_tracking_granted",
        SmsEngagement_tracking_denied: "sms.engagement_tracking_denied",
        TelegramEngagement_tracking_granted: "telegram.engagement_tracking_granted",
        TelegramEngagement_tracking_denied: "telegram.engagement_tracking_denied",
        EmailResubscribed: "email.resubscribed"
      }.freeze
    end
  end
end
