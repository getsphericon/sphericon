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
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AnalyticsEmailRow implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AnalyticsEmailRow} and sets the default values.
     */
    public AnalyticsEmailRow() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AnalyticsEmailRow}
     */
    @jakarta.annotation.Nonnull
    public static AnalyticsEmailRow createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AnalyticsEmailRow();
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
     * Gets the channel property value. The channel property
     * @return a {@link AnalyticsEmailRowChannel}
     */
    @jakarta.annotation.Nullable
    public AnalyticsEmailRowChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the current property value. Email over some Report days; every figure of its own is of the emails sent on them
     * @return a {@link AnalyticsEmailFigures}
     */
    @jakarta.annotation.Nullable
    public AnalyticsEmailFigures getCurrent() {
        return this.backingStore.get("current");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(AnalyticsEmailRowChannel::forValue)); });
        deserializerMap.put("current", (n) -> { this.setCurrent(n.getObjectValue(AnalyticsEmailFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("previous", (n) -> { this.setPrevious(n.getObjectValue(AnalyticsEmailFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("previousRevenuePerRecipient", (n) -> { this.setPreviousRevenuePerRecipient(n.getObjectValue(RevenuePerRecipient::createFromDiscriminatorValue)); });
        deserializerMap.put("reachable", (n) -> { this.setReachable(n.getIntegerValue()); });
        deserializerMap.put("revenuePerRecipient", (n) -> { this.setRevenuePerRecipient(n.getObjectValue(RevenuePerRecipient::createFromDiscriminatorValue)); });
        deserializerMap.put("series", (n) -> { this.setSeries(n.getCollectionOfObjectValues(AnalyticsEmailFigures::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the previous property value. Email over some Report days; every figure of its own is of the emails sent on them
     * @return a {@link AnalyticsEmailFigures}
     */
    @jakarta.annotation.Nullable
    public AnalyticsEmailFigures getPrevious() {
        return this.backingStore.get("previous");
    }
    /**
     * Gets the previousRevenuePerRecipient property value. The same of the messages sent in the period before
     * @return a {@link RevenuePerRecipient}
     */
    @jakarta.annotation.Nullable
    public RevenuePerRecipient getPreviousRevenuePerRecipient() {
        return this.backingStore.get("previousRevenuePerRecipient");
    }
    /**
     * Gets the reachable property value. Contacts a marketing Broadcast on the Channel would reach now
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getReachable() {
        return this.backingStore.get("reachable");
    }
    /**
     * Gets the revenuePerRecipient property value. What the messages sent in the period earned, whenever the Orders were paid. It is not a part of `attributedRevenue`, which is by the day of the Order.
     * @return a {@link RevenuePerRecipient}
     */
    @jakarta.annotation.Nullable
    public RevenuePerRecipient getRevenuePerRecipient() {
        return this.backingStore.get("revenuePerRecipient");
    }
    /**
     * Gets the series property value. The period by `interval`, oldest first; absent without `interval`
     * @return a {@link java.util.List<AnalyticsEmailFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AnalyticsEmailFigures> getSeries() {
        return this.backingStore.get("series");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("current", this.getCurrent());
        writer.writeObjectValue("previous", this.getPrevious());
        writer.writeObjectValue("previousRevenuePerRecipient", this.getPreviousRevenuePerRecipient());
        writer.writeIntegerValue("reachable", this.getReachable());
        writer.writeObjectValue("revenuePerRecipient", this.getRevenuePerRecipient());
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
     * Sets the channel property value. The channel property
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final AnalyticsEmailRowChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the current property value. Email over some Report days; every figure of its own is of the emails sent on them
     * @param value Value to set for the current property.
     */
    public void setCurrent(@jakarta.annotation.Nullable final AnalyticsEmailFigures value) {
        this.backingStore.set("current", value);
    }
    /**
     * Sets the previous property value. Email over some Report days; every figure of its own is of the emails sent on them
     * @param value Value to set for the previous property.
     */
    public void setPrevious(@jakarta.annotation.Nullable final AnalyticsEmailFigures value) {
        this.backingStore.set("previous", value);
    }
    /**
     * Sets the previousRevenuePerRecipient property value. The same of the messages sent in the period before
     * @param value Value to set for the previousRevenuePerRecipient property.
     */
    public void setPreviousRevenuePerRecipient(@jakarta.annotation.Nullable final RevenuePerRecipient value) {
        this.backingStore.set("previousRevenuePerRecipient", value);
    }
    /**
     * Sets the reachable property value. Contacts a marketing Broadcast on the Channel would reach now
     * @param value Value to set for the reachable property.
     */
    public void setReachable(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("reachable", value);
    }
    /**
     * Sets the revenuePerRecipient property value. What the messages sent in the period earned, whenever the Orders were paid. It is not a part of `attributedRevenue`, which is by the day of the Order.
     * @param value Value to set for the revenuePerRecipient property.
     */
    public void setRevenuePerRecipient(@jakarta.annotation.Nullable final RevenuePerRecipient value) {
        this.backingStore.set("revenuePerRecipient", value);
    }
    /**
     * Sets the series property value. The period by `interval`, oldest first; absent without `interval`
     * @param value Value to set for the series property.
     */
    public void setSeries(@jakarta.annotation.Nullable final java.util.List<AnalyticsEmailFigures> value) {
        this.backingStore.set("series", value);
    }
}
