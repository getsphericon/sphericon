# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What an account check found standing in the account's way.
      ConnectionCheckIssue = {
        Unsupported: "unsupported",
        InvalidCredentials: "invalidCredentials",
        PermissionDenied: "permissionDenied",
        SetupRequired: "setupRequired",
        TemporarilyUnavailable: "temporarilyUnavailable"
      }.freeze
    end
  end
end
