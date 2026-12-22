# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why the app cannot use a Connection's stored settings (ADR 0349).
      ConnectionSettingsFault = {
        Unreadable: "unreadable",
        UnsupportedVersion: "unsupportedVersion",
        Invalid: "invalid",
        NotOffered: "notOffered"
      }.freeze
    end
  end
end
