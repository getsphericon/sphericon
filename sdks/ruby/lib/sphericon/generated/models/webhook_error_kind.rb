# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why a delivery to a webhook endpoint failed. A closed set: `timeout` (no answer intime), `blocked_address` (the URL names an address this instance does not permit),`http_status` (a non-2xx answer, see `status`) and `network` (any other transportfailure).
      WebhookErrorKind = {
        Timeout: "timeout",
        Blocked_address: "blocked_address",
        Http_status: "http_status",
        Network: "network"
      }.freeze
    end
  end
end
