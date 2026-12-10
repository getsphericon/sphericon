# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Who runs a recipient domain's mail, read from where its mail goes (its MX hosts), whatever thedomain's name (ADR 0185)
      MailboxProvider = {
        Gmail: "gmail",
        Microsoft_consumer: "microsoft_consumer",
        Microsoft_365: "microsoft_365",
        Yahoo: "yahoo",
        Icloud: "icloud",
        Other: "other"
      }.freeze
    end
  end
end
