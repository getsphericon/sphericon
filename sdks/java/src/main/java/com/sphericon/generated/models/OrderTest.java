package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Composed type wrapper for classes {@link OrderCountTest}, {@link OrderLastTest}, {@link OrderRevenueTest}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class OrderTest implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link OrderTest} and sets the default values.
     */
    public OrderTest() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link OrderTest}
     */
    @jakarta.annotation.Nonnull
    public static OrderTest createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final OrderTest result = new OrderTest();
        final ParseNode mappingValueNode = parseNode.getChildNode("measure");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("count".equalsIgnoreCase(mappingValue)) {
                result.setOrderCountTest(new OrderCountTest());
            } else if ("last".equalsIgnoreCase(mappingValue)) {
                result.setOrderLastTest(new OrderLastTest());
            } else if ("revenue".equalsIgnoreCase(mappingValue)) {
                result.setOrderRevenueTest(new OrderRevenueTest());
            }
        }
        return result;
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getOrderCountTest() != null) {
            return this.getOrderCountTest().getFieldDeserializers();
        } else if (this.getOrderLastTest() != null) {
            return this.getOrderLastTest().getFieldDeserializers();
        } else if (this.getOrderRevenueTest() != null) {
            return this.getOrderRevenueTest().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the OrderCountTest property value. Composed type representation for type {@link OrderCountTest}
     * @return a {@link OrderCountTest}
     */
    @jakarta.annotation.Nullable
    public OrderCountTest getOrderCountTest() {
        return this.backingStore.get("orderCountTest");
    }
    /**
     * Gets the OrderLastTest property value. Composed type representation for type {@link OrderLastTest}
     * @return a {@link OrderLastTest}
     */
    @jakarta.annotation.Nullable
    public OrderLastTest getOrderLastTest() {
        return this.backingStore.get("orderLastTest");
    }
    /**
     * Gets the OrderRevenueTest property value. Composed type representation for type {@link OrderRevenueTest}
     * @return a {@link OrderRevenueTest}
     */
    @jakarta.annotation.Nullable
    public OrderRevenueTest getOrderRevenueTest() {
        return this.backingStore.get("orderRevenueTest");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getOrderCountTest() != null) {
            writer.writeObjectValue(null, this.getOrderCountTest());
        } else if (this.getOrderLastTest() != null) {
            writer.writeObjectValue(null, this.getOrderLastTest());
        } else if (this.getOrderRevenueTest() != null) {
            writer.writeObjectValue(null, this.getOrderRevenueTest());
        }
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the OrderCountTest property value. Composed type representation for type {@link OrderCountTest}
     * @param value Value to set for the OrderCountTest property.
     */
    public void setOrderCountTest(@jakarta.annotation.Nullable final OrderCountTest value) {
        this.backingStore.set("orderCountTest", value);
    }
    /**
     * Sets the OrderLastTest property value. Composed type representation for type {@link OrderLastTest}
     * @param value Value to set for the OrderLastTest property.
     */
    public void setOrderLastTest(@jakarta.annotation.Nullable final OrderLastTest value) {
        this.backingStore.set("orderLastTest", value);
    }
    /**
     * Sets the OrderRevenueTest property value. Composed type representation for type {@link OrderRevenueTest}
     * @param value Value to set for the OrderRevenueTest property.
     */
    public void setOrderRevenueTest(@jakarta.annotation.Nullable final OrderRevenueTest value) {
        this.backingStore.set("orderRevenueTest", value);
    }
}
