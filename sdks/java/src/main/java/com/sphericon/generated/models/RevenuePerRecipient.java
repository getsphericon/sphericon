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
 * Revenue per recipient (ADR 0191): the attributed revenue of a set of messages over its trackedmessages, in the Reporting currency. A message sent untracked, or whose tracking was withdrawnsince, counts on neither side, and an Order in another currency in no sum. A credit of a messagewhose tracking the Workspace&apos;s default withdrew stays in the attributed revenue(`MessageRevenue`) but not in `amount`, so `amount` equals the attributed revenue only while nowithdrawn message holds a credit, and is never above it. It is revenue per tracked message, notper Contact: a Contact who received two messages counts twice.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RevenuePerRecipient implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RevenuePerRecipient} and sets the default values.
     */
    public RevenuePerRecipient() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RevenuePerRecipient}
     */
    @jakarta.annotation.Nonnull
    public static RevenuePerRecipient createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new RevenuePerRecipient();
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
     * Gets the amount property value. Net revenue of the Orders credited to clicks of the tracked messages, refunds included, in the minor unit of the Reporting currency
     * @return a {@link Long}
     */
    @jakarta.annotation.Nullable
    public Long getAmount() {
        return this.backingStore.get("amount");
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
     * Gets the creditClosesAt property value. When the Attribution window of the last tracked message closes, with the window in force now: until then an Order can still be credited and the figure still accrues. Null when no message is tracked.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getCreditClosesAt() {
        return this.backingStore.get("creditClosesAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("amount", (n) -> { this.setAmount(n.getLongValue()); });
        deserializerMap.put("creditClosesAt", (n) -> { this.setCreditClosesAt(n.getStringValue()); });
        deserializerMap.put("reportingCurrency", (n) -> { this.setReportingCurrency(n.getStringValue()); });
        deserializerMap.put("trackedMessages", (n) -> { this.setTrackedMessages(n.getIntegerValue()); });
        deserializerMap.put("value", (n) -> { this.setValue(n.getDoubleValue()); });
        return deserializerMap;
    }
    /**
     * Gets the reportingCurrency property value. The Reporting currency, null until the first order or an owner or admin sets it
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getReportingCurrency() {
        return this.backingStore.get("reportingCurrency");
    }
    /**
     * Gets the trackedMessages property value. The messages that went out tracked and whose tracking was not withdrawn since, the denominator
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getTrackedMessages() {
        return this.backingStore.get("trackedMessages");
    }
    /**
     * Gets the value property value. `amount` over `trackedMessages`, in the minor unit of the Reporting currency, unrounded; null with no Reporting currency or no tracked message
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getValue() {
        return this.backingStore.get("value");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeLongValue("amount", this.getAmount());
        writer.writeStringValue("creditClosesAt", this.getCreditClosesAt());
        writer.writeStringValue("reportingCurrency", this.getReportingCurrency());
        writer.writeIntegerValue("trackedMessages", this.getTrackedMessages());
        writer.writeDoubleValue("value", this.getValue());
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
     * Sets the amount property value. Net revenue of the Orders credited to clicks of the tracked messages, refunds included, in the minor unit of the Reporting currency
     * @param value Value to set for the amount property.
     */
    public void setAmount(@jakarta.annotation.Nullable final Long value) {
        this.backingStore.set("amount", value);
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
     * Sets the creditClosesAt property value. When the Attribution window of the last tracked message closes, with the window in force now: until then an Order can still be credited and the figure still accrues. Null when no message is tracked.
     * @param value Value to set for the creditClosesAt property.
     */
    public void setCreditClosesAt(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("creditClosesAt", value);
    }
    /**
     * Sets the reportingCurrency property value. The Reporting currency, null until the first order or an owner or admin sets it
     * @param value Value to set for the reportingCurrency property.
     */
    public void setReportingCurrency(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("reportingCurrency", value);
    }
    /**
     * Sets the trackedMessages property value. The messages that went out tracked and whose tracking was not withdrawn since, the denominator
     * @param value Value to set for the trackedMessages property.
     */
    public void setTrackedMessages(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("trackedMessages", value);
    }
    /**
     * Sets the value property value. `amount` over `trackedMessages`, in the minor unit of the Reporting currency, unrounded; null with no Reporting currency or no tracked message
     * @param value Value to set for the value property.
     */
    public void setValue(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("value", value);
    }
}
