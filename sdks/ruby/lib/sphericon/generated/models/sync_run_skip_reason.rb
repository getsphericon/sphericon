# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why a record was skipped.
      SyncRunSkipReason = {
        Email_invalid: "email_invalid",
        Phone_invalid: "phone_invalid",
        Data_invalid: "data_invalid",
        Record_unreadable: "record_unreadable",
        Record_unsupported: "record_unsupported"
      }.freeze
    end
  end
end
