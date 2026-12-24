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
 * Revenue of the whole Workspace
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AnalyticsRevenue implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AnalyticsRevenue} and sets the default values.
     */
    public AnalyticsRevenue() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AnalyticsRevenue}
     */
    @jakarta.annotation.Nonnull
    public static AnalyticsRevenue createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AnalyticsRevenue();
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
     * Gets the current property value. The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
     * @return a {@link AnalyticsRevenueFigures}
     */
    @jakarta.annotation.Nullable
    public AnalyticsRevenueFigures getCurrent() {
        return this.backingStore.get("current");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("current", (n) -> { this.setCurrent(n.getObjectValue(AnalyticsRevenueFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("previous", (n) -> { this.setPrevious(n.getObjectValue(AnalyticsRevenueFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("reportingCurrency", (n) -> { this.setReportingCurrency(n.getObjectValue(CurrencyCode::createFromDiscriminatorValue)); });
        deserializerMap.put("series", (n) -> { this.setSeries(n.getCollectionOfObjectValues(AnalyticsRevenueFigures::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the previous property value. The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
     * @return a {@link AnalyticsRevenueFigures}
     */
    @jakarta.annotation.Nullable
    public AnalyticsRevenueFigures getPrevious() {
        return this.backingStore.get("previous");
    }
    /**
     * Gets the reportingCurrency property value. The Reporting currency, null until the first order or an owner or admin sets it; every figure is zero until then
     * @return a {@link CurrencyCode}
     */
    @jakarta.annotation.Nullable
    public CurrencyCode getReportingCurrency() {
        return this.backingStore.get("reportingCurrency");
    }
    /**
     * Gets the series property value. The period by `interval`, oldest first; absent without `interval`
     * @return a {@link java.util.List<AnalyticsRevenueFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AnalyticsRevenueFigures> getSeries() {
        return this.backingStore.get("series");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("current", this.getCurrent());
        writer.writeObjectValue("previous", this.getPrevious());
        writer.writeObjectValue("reportingCurrency", this.getReportingCurrency());
        writer.writeCollectionOfObjectValues("series", this.getSeries());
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
     * Sets the current property value. The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
     * @param value Value to set for the current property.
     */
    public void setCurrent(@jakarta.annotation.Nullable final AnalyticsRevenueFigures value) {
        this.backingStore.set("current", value);
    }
    /**
     * Sets the previous property value. The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
     * @param value Value to set for the previous property.
     */
    public void setPrevious(@jakarta.annotation.Nullable final AnalyticsRevenueFigures value) {
        this.backingStore.set("previous", value);
    }
    /**
     * Sets the reportingCurrency property value. The Reporting currency, null until the first order or an owner or admin sets it; every figure is zero until then
     * @param value Value to set for the reportingCurrency property.
     */
    public void setReportingCurrency(@jakarta.annotation.Nullable final CurrencyCode value) {
        this.backingStore.set("reportingCurrency", value);
    }
    /**
     * Sets the series property value. The period by `interval`, oldest first; absent without `interval`
     * @param value Value to set for the series property.
     */
    public void setSeries(@jakarta.annotation.Nullable final java.util.List<AnalyticsRevenueFigures> value) {
        this.backingStore.set("series", value);
    }
}
