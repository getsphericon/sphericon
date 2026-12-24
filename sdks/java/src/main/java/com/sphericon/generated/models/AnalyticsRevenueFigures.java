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
 * The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AnalyticsRevenueFigures implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AnalyticsRevenueFigures} and sets the default values.
     */
    public AnalyticsRevenueFigures() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AnalyticsRevenueFigures}
     */
    @jakarta.annotation.Nonnull
    public static AnalyticsRevenueFigures createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AnalyticsRevenueFigures();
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
     * Gets the attributedOrders property value. The part of `orders` credited to a Broadcast or an Automation
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getAttributedOrders() {
        return this.backingStore.get("attributedOrders");
    }
    /**
     * Gets the attributedRevenue property value. The part of `revenue` from Orders credited to a click of a Broadcast&apos;s or an Automation&apos;s message
     * @return a {@link Long}
     */
    @jakarta.annotation.Nullable
    public Long getAttributedRevenue() {
        return this.backingStore.get("attributedRevenue");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("attributedOrders", (n) -> { this.setAttributedOrders(n.getIntegerValue()); });
        deserializerMap.put("attributedRevenue", (n) -> { this.setAttributedRevenue(n.getLongValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("orders", (n) -> { this.setOrders(n.getIntegerValue()); });
        deserializerMap.put("revenue", (n) -> { this.setRevenue(n.getLongValue()); });
        deserializerMap.put("to", (n) -> { this.setTo(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the from property value. The first Report day, `YYYY-MM-DD`
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFrom() {
        return this.backingStore.get("from");
    }
    /**
     * Gets the orders property value. Orders completed
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getOrders() {
        return this.backingStore.get("orders");
    }
    /**
     * Gets the revenue property value. Net revenue of every Order, whether or not a message led to it
     * @return a {@link Long}
     */
    @jakarta.annotation.Nullable
    public Long getRevenue() {
        return this.backingStore.get("revenue");
    }
    /**
     * Gets the to property value. The last Report day, included
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTo() {
        return this.backingStore.get("to");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("attributedOrders", this.getAttributedOrders());
        writer.writeLongValue("attributedRevenue", this.getAttributedRevenue());
        writer.writeStringValue("from", this.getFrom());
        writer.writeIntegerValue("orders", this.getOrders());
        writer.writeLongValue("revenue", this.getRevenue());
        writer.writeStringValue("to", this.getTo());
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
     * Sets the attributedOrders property value. The part of `orders` credited to a Broadcast or an Automation
     * @param value Value to set for the attributedOrders property.
     */
    public void setAttributedOrders(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("attributedOrders", value);
    }
    /**
     * Sets the attributedRevenue property value. The part of `revenue` from Orders credited to a click of a Broadcast&apos;s or an Automation&apos;s message
     * @param value Value to set for the attributedRevenue property.
     */
    public void setAttributedRevenue(@jakarta.annotation.Nullable final Long value) {
        this.backingStore.set("attributedRevenue", value);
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
     * Sets the from property value. The first Report day, `YYYY-MM-DD`
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the orders property value. Orders completed
     * @param value Value to set for the orders property.
     */
    public void setOrders(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("orders", value);
    }
    /**
     * Sets the revenue property value. Net revenue of every Order, whether or not a message led to it
     * @param value Value to set for the revenue property.
     */
    public void setRevenue(@jakarta.annotation.Nullable final Long value) {
        this.backingStore.set("revenue", value);
    }
    /**
     * Sets the to property value. The last Report day, included
     * @param value Value to set for the to property.
     */
    public void setTo(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("to", value);
    }
}
