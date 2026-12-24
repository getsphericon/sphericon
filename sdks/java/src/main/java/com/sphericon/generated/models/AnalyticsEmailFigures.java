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
 * Email over some Report days; every figure of its own is of the emails sent on them
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AnalyticsEmailFigures implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AnalyticsEmailFigures} and sets the default values.
     */
    public AnalyticsEmailFigures() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AnalyticsEmailFigures}
     */
    @jakarta.annotation.Nonnull
    public static AnalyticsEmailFigures createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AnalyticsEmailFigures();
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
     * Gets the bounced property value. Emails that bounced, confirmation emails included
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getBounced() {
        return this.backingStore.get("bounced");
    }
    /**
     * Gets the clickToOpenRate property value. Clicked  opened (01)
     * @return a {@link OpenRate}
     */
    @jakarta.annotation.Nullable
    public OpenRate getClickToOpenRate() {
        return this.backingStore.get("clickToOpenRate");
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
     * Gets the complained property value. Emails a person marked as spam, confirmation emails included
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getComplained() {
        return this.backingStore.get("complained");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(14);
        deserializerMap.put("bounced", (n) -> { this.setBounced(n.getIntegerValue()); });
        deserializerMap.put("clickToOpenRate", (n) -> { this.setClickToOpenRate(n.getObjectValue(OpenRate::createFromDiscriminatorValue)); });
        deserializerMap.put("cohort", (n) -> { this.setCohort(n.getObjectValue(AnalyticsClickCohort::createFromDiscriminatorValue)); });
        deserializerMap.put("complained", (n) -> { this.setComplained(n.getIntegerValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("machineOpened", (n) -> { this.setMachineOpened(n.getObjectValue(OpenCount::createFromDiscriminatorValue)); });
        deserializerMap.put("opened", (n) -> { this.setOpened(n.getObjectValue(OpenCount::createFromDiscriminatorValue)); });
        deserializerMap.put("openRate", (n) -> { this.setOpenRate(n.getObjectValue(OpenRate::createFromDiscriminatorValue)); });
        deserializerMap.put("sent", (n) -> { this.setSent(n.getIntegerValue()); });
        deserializerMap.put("subscribed", (n) -> { this.setSubscribed(n.getIntegerValue()); });
        deserializerMap.put("surfaces", (n) -> { this.setSurfaces(n.getObjectValue(AnalyticsSurfaces::createFromDiscriminatorValue)); });
        deserializerMap.put("to", (n) -> { this.setTo(n.getStringValue()); });
        deserializerMap.put("unconfirmed", (n) -> { this.setUnconfirmed(n.getIntegerValue()); });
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
     * Gets the machineOpened property value. Tracked emails a machine opened, in no rate
     * @return a {@link OpenCount}
     */
    @jakarta.annotation.Nullable
    public OpenCount getMachineOpened() {
        return this.backingStore.get("machineOpened");
    }
    /**
     * Gets the opened property value. Tracked emails a person opened, each once
     * @return a {@link OpenCount}
     */
    @jakarta.annotation.Nullable
    public OpenCount getOpened() {
        return this.backingStore.get("opened");
    }
    /**
     * Gets the openRate property value. Opened  tracked (01)
     * @return a {@link OpenRate}
     */
    @jakarta.annotation.Nullable
    public OpenRate getOpenRate() {
        return this.backingStore.get("openRate");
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
        writer.writeIntegerValue("bounced", this.getBounced());
        writer.writeObjectValue("clickToOpenRate", this.getClickToOpenRate());
        writer.writeObjectValue("cohort", this.getCohort());
        writer.writeIntegerValue("complained", this.getComplained());
        writer.writeStringValue("from", this.getFrom());
        writer.writeObjectValue("machineOpened", this.getMachineOpened());
        writer.writeObjectValue("opened", this.getOpened());
        writer.writeObjectValue("openRate", this.getOpenRate());
        writer.writeIntegerValue("sent", this.getSent());
        writer.writeIntegerValue("subscribed", this.getSubscribed());
        writer.writeObjectValue("surfaces", this.getSurfaces());
        writer.writeStringValue("to", this.getTo());
        writer.writeIntegerValue("unconfirmed", this.getUnconfirmed());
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
     * Sets the bounced property value. Emails that bounced, confirmation emails included
     * @param value Value to set for the bounced property.
     */
    public void setBounced(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("bounced", value);
    }
    /**
     * Sets the clickToOpenRate property value. Clicked  opened (01)
     * @param value Value to set for the clickToOpenRate property.
     */
    public void setClickToOpenRate(@jakarta.annotation.Nullable final OpenRate value) {
        this.backingStore.set("clickToOpenRate", value);
    }
    /**
     * Sets the cohort property value. The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
     * @param value Value to set for the cohort property.
     */
    public void setCohort(@jakarta.annotation.Nullable final AnalyticsClickCohort value) {
        this.backingStore.set("cohort", value);
    }
    /**
     * Sets the complained property value. Emails a person marked as spam, confirmation emails included
     * @param value Value to set for the complained property.
     */
    public void setComplained(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("complained", value);
    }
    /**
     * Sets the from property value. The first Report day, `YYYY-MM-DD`
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the machineOpened property value. Tracked emails a machine opened, in no rate
     * @param value Value to set for the machineOpened property.
     */
    public void setMachineOpened(@jakarta.annotation.Nullable final OpenCount value) {
        this.backingStore.set("machineOpened", value);
    }
    /**
     * Sets the opened property value. Tracked emails a person opened, each once
     * @param value Value to set for the opened property.
     */
    public void setOpened(@jakarta.annotation.Nullable final OpenCount value) {
        this.backingStore.set("opened", value);
    }
    /**
     * Sets the openRate property value. Opened  tracked (01)
     * @param value Value to set for the openRate property.
     */
    public void setOpenRate(@jakarta.annotation.Nullable final OpenRate value) {
        this.backingStore.set("openRate", value);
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
     * Sets the unsubscribed property value. Times a person unsubscribed on the Channel
     * @param value Value to set for the unsubscribed property.
     */
    public void setUnsubscribed(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("unsubscribed", value);
    }
}
