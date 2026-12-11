package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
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
 * A test of how many Orders a Contact has: at least or at most `times`, over all time or within thelast `withinDays` days of their placement. &quot;No Order in 90 days&quot; is atMost 0 within 90 days, whicha Contact who never ordered also meets. A cancelled Order is not counted; a refunded one is, inany currency (ADR 0162).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class OrderCountTest implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link OrderCountTest} and sets the default values.
     */
    public OrderCountTest() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link OrderCountTest}
     */
    @jakarta.annotation.Nonnull
    public static OrderCountTest createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new OrderCountTest();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("line", (n) -> { this.setLine(n.getObjectValue(LineFilter::createFromDiscriminatorValue)); });
        deserializerMap.put("measure", (n) -> { this.setMeasure(n.getEnumValue(OrderCountTestMeasure::forValue)); });
        deserializerMap.put("operator", (n) -> { this.setOperator(n.getEnumValue(EventCountOperator::forValue)); });
        deserializerMap.put("times", (n) -> { this.setTimes(n.getIntegerValue()); });
        deserializerMap.put("withinDays", (n) -> { this.setWithinDays(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the line property value. Narrow the Orders to those with a line matching this filter on the line&apos;s keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the measure is taken over the Orders that pass, whole.
     * @return a {@link LineFilter}
     */
    @jakarta.annotation.Nullable
    public LineFilter getLine() {
        return this.backingStore.get("line");
    }
    /**
     * Gets the measure property value. The measure property
     * @return a {@link OrderCountTestMeasure}
     */
    @jakarta.annotation.Nullable
    public OrderCountTestMeasure getMeasure() {
        return this.backingStore.get("measure");
    }
    /**
     * Gets the operator property value. How the count is bounded
     * @return a {@link EventCountOperator}
     */
    @jakarta.annotation.Nullable
    public EventCountOperator getOperator() {
        return this.backingStore.get("operator");
    }
    /**
     * Gets the times property value. The bound: zero or more
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getTimes() {
        return this.backingStore.get("times");
    }
    /**
     * Gets the withinDays property value. Count only the Orders placed in the last this many days; absent counts all time
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getWithinDays() {
        return this.backingStore.get("withinDays");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("line", this.getLine());
        writer.writeEnumValue("measure", this.getMeasure());
        writer.writeEnumValue("operator", this.getOperator());
        writer.writeIntegerValue("times", this.getTimes());
        writer.writeIntegerValue("withinDays", this.getWithinDays());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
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
     * Sets the line property value. Narrow the Orders to those with a line matching this filter on the line&apos;s keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the measure is taken over the Orders that pass, whole.
     * @param value Value to set for the line property.
     */
    public void setLine(@jakarta.annotation.Nullable final LineFilter value) {
        this.backingStore.set("line", value);
    }
    /**
     * Sets the measure property value. The measure property
     * @param value Value to set for the measure property.
     */
    public void setMeasure(@jakarta.annotation.Nullable final OrderCountTestMeasure value) {
        this.backingStore.set("measure", value);
    }
    /**
     * Sets the operator property value. How the count is bounded
     * @param value Value to set for the operator property.
     */
    public void setOperator(@jakarta.annotation.Nullable final EventCountOperator value) {
        this.backingStore.set("operator", value);
    }
    /**
     * Sets the times property value. The bound: zero or more
     * @param value Value to set for the times property.
     */
    public void setTimes(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("times", value);
    }
    /**
     * Sets the withinDays property value. Count only the Orders placed in the last this many days; absent counts all time
     * @param value Value to set for the withinDays property.
     */
    public void setWithinDays(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("withinDays", value);
    }
}
