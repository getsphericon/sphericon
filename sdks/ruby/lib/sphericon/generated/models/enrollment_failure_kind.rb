# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why an Enrollment failed. A closed set: `invalid_body` (an HTTP step's body did not renderto valid JSON), `timeout` (no answer in time), `blocked_address` (the URL names an addressthis instance does not permit), `http_status` (a non-2xx answer, see `status`) and`network` (any other transport failure) and `execution` (another Step execution failure).
      EnrollmentFailureKind = {
        Execution: "execution",
        Invalid_body: "invalid_body",
        Timeout: "timeout",
        Blocked_address: "blocked_address",
        Http_status: "http_status",
        Network: "network"
      }.freeze
    end
  end
end
