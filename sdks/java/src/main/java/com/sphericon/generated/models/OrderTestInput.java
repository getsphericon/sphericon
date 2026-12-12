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
 * Composed type wrapper for classes {@link OrderCountTestInput}, {@link OrderLastTestInput}, {@link OrderRevenueTestInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class OrderTestInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link OrderTestInput} and sets the default values.
     */
    public OrderTestInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link OrderTestInput}
     */
    @jakarta.annotation.Nonnull
    public static OrderTestInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final OrderTestInput result = new OrderTestInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("measure");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("count".equalsIgnoreCase(mappingValue)) {
                result.setOrderCountTestInput(new OrderCountTestInput());
            } else if ("last".equalsIgnoreCase(mappingValue)) {
                result.setOrderLastTestInput(new OrderLastTestInput());
            } else if ("revenue".equalsIgnoreCase(mappingValue)) {
                result.setOrderRevenueTestInput(new OrderRevenueTestInput());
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
        if (this.getOrderCountTestInput() != null) {
            return this.getOrderCountTestInput().getFieldDeserializers();
        } else if (this.getOrderLastTestInput() != null) {
            return this.getOrderLastTestInput().getFieldDeserializers();
        } else if (this.getOrderRevenueTestInput() != null) {
            return this.getOrderRevenueTestInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the OrderCountTestInput property value. Composed type representation for type {@link OrderCountTestInput}
     * @return a {@link OrderCountTestInput}
     */
    @jakarta.annotation.Nullable
    public OrderCountTestInput getOrderCountTestInput() {
        return this.backingStore.get("orderCountTestInput");
    }
    /**
     * Gets the OrderLastTestInput property value. Composed type representation for type {@link OrderLastTestInput}
     * @return a {@link OrderLastTestInput}
     */
    @jakarta.annotation.Nullable
    public OrderLastTestInput getOrderLastTestInput() {
        return this.backingStore.get("orderLastTestInput");
    }
    /**
     * Gets the OrderRevenueTestInput property value. Composed type representation for type {@link OrderRevenueTestInput}
     * @return a {@link OrderRevenueTestInput}
     */
    @jakarta.annotation.Nullable
    public OrderRevenueTestInput getOrderRevenueTestInput() {
        return this.backingStore.get("orderRevenueTestInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getOrderCountTestInput() != null) {
            writer.writeObjectValue(null, this.getOrderCountTestInput());
        } else if (this.getOrderLastTestInput() != null) {
            writer.writeObjectValue(null, this.getOrderLastTestInput());
        } else if (this.getOrderRevenueTestInput() != null) {
            writer.writeObjectValue(null, this.getOrderRevenueTestInput());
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
     * Sets the OrderCountTestInput property value. Composed type representation for type {@link OrderCountTestInput}
     * @param value Value to set for the OrderCountTestInput property.
     */
    public void setOrderCountTestInput(@jakarta.annotation.Nullable final OrderCountTestInput value) {
        this.backingStore.set("orderCountTestInput", value);
    }
    /**
     * Sets the OrderLastTestInput property value. Composed type representation for type {@link OrderLastTestInput}
     * @param value Value to set for the OrderLastTestInput property.
     */
    public void setOrderLastTestInput(@jakarta.annotation.Nullable final OrderLastTestInput value) {
        this.backingStore.set("orderLastTestInput", value);
    }
    /**
     * Sets the OrderRevenueTestInput property value. Composed type representation for type {@link OrderRevenueTestInput}
     * @param value Value to set for the OrderRevenueTestInput property.
     */
    public void setOrderRevenueTestInput(@jakarta.annotation.Nullable final OrderRevenueTestInput value) {
        this.backingStore.set("orderRevenueTestInput", value);
    }
}
