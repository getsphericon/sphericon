# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # A key of a line of an Order, the product keys an Order keeps (ADR 0162): what a line filter tests
      LineKey = {
        Product_id: "product_id",
        Sku: "sku",
        Name: "name",
        Category: "category",
        Brand: "brand",
        Variant: "variant",
        Quantity: "quantity",
        Price: "price"
      }.freeze
    end
  end
end
