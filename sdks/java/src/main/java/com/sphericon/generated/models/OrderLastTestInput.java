package com.sphericon.generated.models;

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
 * A test of when a Contact&apos;s last Order was placed: a Contact with no Order, or only cancelledones, matches none of them (ADR 0162)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class OrderLastTestInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link OrderLastTestInput} and sets the default values.
     */
    public OrderLastTestInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link OrderLastTestInput}
     */
    @jakarta.annotation.Nonnull
    public static OrderLastTestInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new OrderLastTestInput();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("line", (n) -> { this.setLine(n.getObjectValue(LineFilterInput::createFromDiscriminatorValue)); });
        deserializerMap.put("measure", (n) -> { this.setMeasure(n.getEnumValue(OrderLastTestInputMeasure::forValue)); });
        deserializerMap.put("when", (n) -> { this.setWhen(n.getObjectValue(OrderLastWhenInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the line property value. Narrow the Orders to those with a line matching this filter on the line&apos;s keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the last Order is the last of those that pass.
     * @return a {@link LineFilterInput}
     */
    @jakarta.annotation.Nullable
    public LineFilterInput getLine() {
        return this.backingStore.get("line");
    }
    /**
     * Gets the measure property value. The measure property
     * @return a {@link OrderLastTestInputMeasure}
     */
    @jakarta.annotation.Nullable
    public OrderLastTestInputMeasure getMeasure() {
        return this.backingStore.get("measure");
    }
    /**
     * Gets the when property value. Before or after a moment, or within the last days, of the placement of the last Order
     * @return a {@link OrderLastWhenInput}
     */
    @jakarta.annotation.Nullable
    public OrderLastWhenInput getWhen() {
        return this.backingStore.get("when");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("line", this.getLine());
        writer.writeEnumValue("measure", this.getMeasure());
        writer.writeObjectValue("when", this.getWhen());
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
     * Sets the line property value. Narrow the Orders to those with a line matching this filter on the line&apos;s keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the last Order is the last of those that pass.
     * @param value Value to set for the line property.
     */
    public void setLine(@jakarta.annotation.Nullable final LineFilterInput value) {
        this.backingStore.set("line", value);
    }
    /**
     * Sets the measure property value. The measure property
     * @param value Value to set for the measure property.
     */
    public void setMeasure(@jakarta.annotation.Nullable final OrderLastTestInputMeasure value) {
        this.backingStore.set("measure", value);
    }
    /**
     * Sets the when property value. Before or after a moment, or within the last days, of the placement of the last Order
     * @param value Value to set for the when property.
     */
    public void setWhen(@jakarta.annotation.Nullable final OrderLastWhenInput value) {
        this.backingStore.set("when", value);
    }
}
