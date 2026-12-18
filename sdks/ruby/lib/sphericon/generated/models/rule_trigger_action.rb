# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # An available System action that can fire a Rule on at least one Channel.
      RuleTriggerAction = {
        AutomationCompleted: "automation.completed",
        AutomationEnrolled: "automation.enrolled",
        AutomationExited: "automation.exited",
        AutomationGoal_reached: "automation.goal_reached",
        ContactCreated: "contact.created",
        ContactField_changed: "contact.field_changed",
        ContactTagged: "contact.tagged",
        ContactUntagged: "contact.untagged",
        EmailClicked: "email.clicked",
        EmailEngagement_tracking_denied: "email.engagement_tracking_denied",
        EmailEngagement_tracking_granted: "email.engagement_tracking_granted",
        EmailOpened: "email.opened",
        EmailResubscribed: "email.resubscribed",
        EmailUnsubscribed: "email.unsubscribed",
        MarketingConfirmed: "marketing.confirmed",
        Onsite_formSubmitted: "onsite_form.submitted",
        SmsClicked: "sms.clicked",
        SmsConfirmed: "sms.confirmed",
        SmsDelivered: "sms.delivered",
        SmsEngagement_tracking_denied: "sms.engagement_tracking_denied",
        SmsEngagement_tracking_granted: "sms.engagement_tracking_granted",
        SmsReceived: "sms.received",
        SmsUndelivered: "sms.undelivered",
        SmsUnsubscribed: "sms.unsubscribed",
        TelegramBound: "telegram.bound",
        TelegramClicked: "telegram.clicked",
        TelegramEngagement_tracking_denied: "telegram.engagement_tracking_denied",
        TelegramEngagement_tracking_granted: "telegram.engagement_tracking_granted",
        TelegramReceived: "telegram.received",
        TelegramResubscribed: "telegram.resubscribed",
        TelegramUnbound: "telegram.unbound",
        TelegramUnsubscribed: "telegram.unsubscribed"
      }.freeze
    end
  end
end
