package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A key of a line of an Order, the product keys an Order keeps (ADR 0162): what a line filter tests
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum LineKey implements ValuedEnum {
    Product_id("product_id"),
    Sku("sku"),
    Name("name"),
    Category("category"),
    Brand("brand"),
    Variant("variant"),
    Quantity("quantity"),
    Price("price");
    public final String value;
    LineKey(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static LineKey forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "product_id": return Product_id;
            case "sku": return Sku;
            case "name": return Name;
            case "category": return Category;
            case "brand": return Brand;
            case "variant": return Variant;
            case "quantity": return Quantity;
            case "price": return Price;
            default: return null;
        }
    }
}
