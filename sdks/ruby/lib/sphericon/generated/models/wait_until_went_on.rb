# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why a Wait until went on at once: its moment has passed (`past`), the Contact holds no date in thefield (`no_date`), or the moment lies more than 366 days ahead (`beyond_bound`).
      WaitUntilWentOn = {
        Past: "past",
        No_date: "no_date",
        Beyond_bound: "beyond_bound"
      }.freeze
    end
  end
end
