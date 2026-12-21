# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # The versions of the external API (ADR 0222), each the date it was released on, oldest first. Thelast is the current one. A client names the version it speaks in the `Sphericon-Version` requestheader, and a credential (an API token, an Agent connection) and a Webhook endpoint pin thecurrent one when they are created. A version is added here and nowhere else: the server and itsSDKs read it from this enum. It lives in the common contract because the `unknown_api_version`refusal lists the served ones in `ProblemDetails.servedVersions`; only /api sends it.
      ApiVersion = {
        TwoZeroTwoSixOneTwoOneZero: "2026-12-10"
      }.freeze
    end
  end
end
