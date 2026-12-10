# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # How a Confirmation was obtained, strongest first: a double opt-in (the person clicked the link), a keyword (the person texted START), imported (consent an API client or an import collected itself, with its evidence), grandfathered (a prior basis asserted when confirmed opt-in was turned on). A Confirmation is replaced only by a stronger one.
      ConfirmationProvenance = {
        Double_opt_in: "double_opt_in",
        Keyword: "keyword",
        Imported: "imported",
        Grandfathered: "grandfathered"
      }.freeze
    end
  end
end
