# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why an HTTP step kept no body of a 2xx response (ADR 0161): it was not JSON (or held a NULcharacter, which cannot be stored), it was JSON but not an object, or it weighed more than anEvent's properties may (32 KiB).
      HttpBodyDropped = {
        Not_json: "not_json",
        Not_object: "not_object",
        Too_large: "too_large"
      }.freeze
    end
  end
end
