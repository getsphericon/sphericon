# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # The action of an Event that Sphericon records.
      SystemEventAction = {
        Onsite_formShown: "onsite_form.shown",
        Onsite_formClosed: "onsite_form.closed",
        Onsite_formClicked: "onsite_form.clicked",
        Onsite_formSubmitted: "onsite_form.submitted",
        ContactCreated: "contact.created",
        MessageClicked: "message.clicked",
        MessageSent: "message.sent",
        MessageSkipped: "message.skipped",
        MessageFailed: "message.failed",
        MessageUnconfirmed: "message.unconfirmed",
        EmailDelivered: "email.delivered",
        EmailDelayed: "email.delayed",
        EmailDropped: "email.dropped",
        EmailOpened: "email.opened",
        EmailUnsubscribed: "email.unsubscribed",
        EmailBounced: "email.bounced",
        EmailComplained: "email.complained",
        EmailConfirmed: "email.confirmed",
        ContactTagged: "contact.tagged",
        ContactUntagged: "contact.untagged",
        ContactField_changed: "contact.field_changed",
        AutomationEnrolled: "automation.enrolled",
        AutomationCompleted: "automation.completed",
        AutomationGoal_reached: "automation.goal_reached",
        AutomationExited: "automation.exited",
        AutomationFailed: "automation.failed",
        TelegramBound: "telegram.bound",
        TelegramUnbound: "telegram.unbound",
        TelegramReceived: "telegram.received",
        TelegramUnsubscribed: "telegram.unsubscribed",
        TelegramResubscribed: "telegram.resubscribed",
        SmsReceived: "sms.received",
        SmsDelivered: "sms.delivered",
        SmsUndelivered: "sms.undelivered",
        SmsConfirmed: "sms.confirmed",
        SmsUnsubscribed: "sms.unsubscribed",
        EmailEngagement_tracking_granted: "email.engagement_tracking_granted",
        EmailEngagement_tracking_denied: "email.engagement_tracking_denied",
        SmsEngagement_tracking_granted: "sms.engagement_tracking_granted",
        SmsEngagement_tracking_denied: "sms.engagement_tracking_denied",
        TelegramEngagement_tracking_granted: "telegram.engagement_tracking_granted",
        TelegramEngagement_tracking_denied: "telegram.engagement_tracking_denied",
        EmailResubscribed: "email.resubscribed",
        ContactErased: "contact.erased",
        ContactConsent_superseded: "contact.consent_superseded",
        ContactOpt_outs_carried: "contact.opt_outs_carried"
      }.freeze
    end
  end
end
