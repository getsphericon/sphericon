# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # How a person stopped on a Channel (ADR 0077, ADR 0213): a STOP keyword or `/stop` (keyword), a message's unsubscribe button (button) or link, on email the page that link leads to (link), a mailbox provider's one-click request on an email's `List-Unsubscribe` link (one_click), a blocked bot (block), a send the provider refused because the person had stopped at the provider (refused_send), an opt-out recorded by hand in the app or by an Agent connection, which reached the Workspace by another route (manual), one recorded through the external API by an API token (api), the one opt-out the customer's server lifts (ADR 0270), one brought by an import from another platform (imported), one carried from the Contact's previous email or phone when it changed (address_change), or one a Rule's Action or an Automation's Step recorded (action, ADR 0277)
      OptOutVia = {
        Keyword: "keyword",
        Button: "button",
        Block: "block",
        Link: "link",
        One_click: "one_click",
        Refused_send: "refused_send",
        Manual: "manual",
        Api: "api",
        Imported: "imported",
        Address_change: "address_change",
        Action: "action"
      }.freeze
    end
  end
end
