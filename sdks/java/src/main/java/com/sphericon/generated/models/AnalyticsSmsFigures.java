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
 * SMS over some Report days
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AnalyticsSmsFigures implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AnalyticsSmsFigures} and sets the default values.
     */
    public AnalyticsSmsFigures() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AnalyticsSmsFigures}
     */
    @jakarta.annotation.Nonnull
    public static AnalyticsSmsFigures createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AnalyticsSmsFigures();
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
     * Gets the cohort property value. The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
     * @return a {@link AnalyticsClickCohort}
     */
    @jakarta.annotation.Nullable
    public AnalyticsClickCohort getCohort() {
        return this.backingStore.get("cohort");
    }
    /**
     * Gets the delivered property value. Of the texts sent, those the provider reported delivered
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getDelivered() {
        return this.backingStore.get("delivered");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(12);
        deserializerMap.put("cohort", (n) -> { this.setCohort(n.getObjectValue(AnalyticsClickCohort::createFromDiscriminatorValue)); });
        deserializerMap.put("delivered", (n) -> { this.setDelivered(n.getIntegerValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("received", (n) -> { this.setReceived(n.getIntegerValue()); });
        deserializerMap.put("sent", (n) -> { this.setSent(n.getIntegerValue()); });
        deserializerMap.put("subscribed", (n) -> { this.setSubscribed(n.getIntegerValue()); });
        deserializerMap.put("surfaces", (n) -> { this.setSurfaces(n.getObjectValue(AnalyticsSurfaces::createFromDiscriminatorValue)); });
        deserializerMap.put("to", (n) -> { this.setTo(n.getStringValue()); });
        deserializerMap.put("unconfirmed", (n) -> { this.setUnconfirmed(n.getIntegerValue()); });
        deserializerMap.put("undelivered", (n) -> { this.setUndelivered(n.getIntegerValue()); });
        deserializerMap.put("undeliveredRate", (n) -> { this.setUndeliveredRate(n.getFloatValue()); });
        deserializerMap.put("unsubscribed", (n) -> { this.setUnsubscribed(n.getIntegerValue()); });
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
     * Gets the received property value. Texts received from people on those days
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getReceived() {
        return this.backingStore.get("received");
    }
    /**
     * Gets the sent property value. Messages sent
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSent() {
        return this.backingStore.get("sent");
    }
    /**
     * Gets the subscribed property value. Times a person confirmed a subscription to the Channel, or on Telegram started the bot again. A Contact added without a confirmation and a return to email are not counted here, and are in `reachable`.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSubscribed() {
        return this.backingStore.get("subscribed");
    }
    /**
     * Gets the surfaces property value. `sent` by what asked for it
     * @return a {@link AnalyticsSurfaces}
     */
    @jakarta.annotation.Nullable
    public AnalyticsSurfaces getSurfaces() {
        return this.backingStore.get("surfaces");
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
     * Gets the unconfirmed property value. Messages handed to the provider whose answer never came: in no other figure, never sent again
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUnconfirmed() {
        return this.backingStore.get("unconfirmed");
    }
    /**
     * Gets the undelivered property value. Of the texts sent, those the provider reported undelivered
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUndelivered() {
        return this.backingStore.get("undelivered");
    }
    /**
     * Gets the undeliveredRate property value. Undelivered  sent (01)
     * @return a {@link Float}
     */
    @jakarta.annotation.Nullable
    public Float getUndeliveredRate() {
        return this.backingStore.get("undeliveredRate");
    }
    /**
     * Gets the unsubscribed property value. Times a person unsubscribed on the Channel
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUnsubscribed() {
        return this.backingStore.get("unsubscribed");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("cohort", this.getCohort());
        writer.writeIntegerValue("delivered", this.getDelivered());
        writer.writeStringValue("from", this.getFrom());
        writer.writeIntegerValue("received", this.getReceived());
        writer.writeIntegerValue("sent", this.getSent());
        writer.writeIntegerValue("subscribed", this.getSubscribed());
        writer.writeObjectValue("surfaces", this.getSurfaces());
        writer.writeStringValue("to", this.getTo());
        writer.writeIntegerValue("unconfirmed", this.getUnconfirmed());
        writer.writeIntegerValue("undelivered", this.getUndelivered());
        writer.writeFloatValue("undeliveredRate", this.getUndeliveredRate());
        writer.writeIntegerValue("unsubscribed", this.getUnsubscribed());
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
     * Sets the cohort property value. The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
     * @param value Value to set for the cohort property.
     */
    public void setCohort(@jakarta.annotation.Nullable final AnalyticsClickCohort value) {
        this.backingStore.set("cohort", value);
    }
    /**
     * Sets the delivered property value. Of the texts sent, those the provider reported delivered
     * @param value Value to set for the delivered property.
     */
    public void setDelivered(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("delivered", value);
    }
    /**
     * Sets the from property value. The first Report day, `YYYY-MM-DD`
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the received property value. Texts received from people on those days
     * @param value Value to set for the received property.
     */
    public void setReceived(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("received", value);
    }
    /**
     * Sets the sent property value. Messages sent
     * @param value Value to set for the sent property.
     */
    public void setSent(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("sent", value);
    }
    /**
     * Sets the subscribed property value. Times a person confirmed a subscription to the Channel, or on Telegram started the bot again. A Contact added without a confirmation and a return to email are not counted here, and are in `reachable`.
     * @param value Value to set for the subscribed property.
     */
    public void setSubscribed(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("subscribed", value);
    }
    /**
     * Sets the surfaces property value. `sent` by what asked for it
     * @param value Value to set for the surfaces property.
     */
    public void setSurfaces(@jakarta.annotation.Nullable final AnalyticsSurfaces value) {
        this.backingStore.set("surfaces", value);
    }
    /**
     * Sets the to property value. The last Report day, included
     * @param value Value to set for the to property.
     */
    public void setTo(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("to", value);
    }
    /**
     * Sets the unconfirmed property value. Messages handed to the provider whose answer never came: in no other figure, never sent again
     * @param value Value to set for the unconfirmed property.
     */
    public void setUnconfirmed(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("unconfirmed", value);
    }
    /**
     * Sets the undelivered property value. Of the texts sent, those the provider reported undelivered
     * @param value Value to set for the undelivered property.
     */
    public void setUndelivered(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("undelivered", value);
    }
    /**
     * Sets the undeliveredRate property value. Undelivered  sent (01)
     * @param value Value to set for the undeliveredRate property.
     */
    public void setUndeliveredRate(@jakarta.annotation.Nullable final Float value) {
        this.backingStore.set("undeliveredRate", value);
    }
    /**
     * Sets the unsubscribed property value. Times a person unsubscribed on the Channel
     * @param value Value to set for the unsubscribed property.
     */
    public void setUnsubscribed(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("unsubscribed", value);
    }
}
