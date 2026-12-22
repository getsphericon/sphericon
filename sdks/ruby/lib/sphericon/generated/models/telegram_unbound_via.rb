# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why a Contact lost a Telegram chat: the chat proved to be another Contact's by a start link (`moved`), or Telegram no longer reaches it, a deactivated user or a chat that does not exist (`gone`)
      TelegramUnboundVia = {
        Moved: "moved",
        Gone: "gone"
      }.freeze
    end
  end
end
