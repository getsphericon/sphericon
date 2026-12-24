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
 * The Engagement tracking consent of one Destination on one Channel (ADR 0120)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EngagementTrackingConsent implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EngagementTrackingConsent} and sets the default values.
     */
    public EngagementTrackingConsent() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EngagementTrackingConsent}
     */
    @jakarta.annotation.Nonnull
    public static EngagementTrackingConsent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EngagementTrackingConsent();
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
     * Gets the capturedGrant property value. Whether a grant was given through a link of a Captured message: it then holds only for sends that a Test inbox captures
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCapturedGrant() {
        return this.backingStore.get("capturedGrant");
    }
    /**
     * Gets the channel property value. The Channel
     * @return a {@link EngagementTrackingChannel}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the destination property value. Normalized destination: the lower-cased email address on `email`, the number in E.164 on `sms`, the Telegram user id on `telegram`
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * Gets the effective property value. Whether the Destination&apos;s opens and clicks are tracked: what the consent says, else the Workspace&apos;s default
     * @return a {@link EngagementTrackingDecision}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingDecision getEffective() {
        return this.backingStore.get("effective");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("capturedGrant", (n) -> { this.setCapturedGrant(n.getBooleanValue()); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(EngagementTrackingChannel::forValue)); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getStringValue()); });
        deserializerMap.put("effective", (n) -> { this.setEffective(n.getEnumValue(EngagementTrackingDecision::forValue)); });
        deserializerMap.put("provenance", (n) -> { this.setProvenance(n.getEnumValue(EngagementTrackingProvenance::forValue)); });
        deserializerMap.put("state", (n) -> { this.setState(n.getEnumValue(EngagementTrackingReading::forValue)); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the provenance property value. Who recorded the consent; null while none is recorded
     * @return a {@link EngagementTrackingProvenance}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingProvenance getProvenance() {
        return this.backingStore.get("provenance");
    }
    /**
     * Gets the state property value. The consent recorded, or `default` where none is
     * @return a {@link EngagementTrackingReading}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingReading getState() {
        return this.backingStore.get("state");
    }
    /**
     * Gets the updatedAt property value. When the consent last changed; null while none is recorded
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getUpdatedAt() {
        return this.backingStore.get("updatedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeBooleanValue("capturedGrant", this.getCapturedGrant());
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeStringValue("destination", this.getDestination());
        writer.writeEnumValue("effective", this.getEffective());
        writer.writeEnumValue("provenance", this.getProvenance());
        writer.writeEnumValue("state", this.getState());
        writer.writeObjectValue("updatedAt", this.getUpdatedAt());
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
     * Sets the capturedGrant property value. Whether a grant was given through a link of a Captured message: it then holds only for sends that a Test inbox captures
     * @param value Value to set for the capturedGrant property.
     */
    public void setCapturedGrant(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("capturedGrant", value);
    }
    /**
     * Sets the channel property value. The Channel
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final EngagementTrackingChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the destination property value. Normalized destination: the lower-cased email address on `email`, the number in E.164 on `sms`, the Telegram user id on `telegram`
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the effective property value. Whether the Destination&apos;s opens and clicks are tracked: what the consent says, else the Workspace&apos;s default
     * @param value Value to set for the effective property.
     */
    public void setEffective(@jakarta.annotation.Nullable final EngagementTrackingDecision value) {
        this.backingStore.set("effective", value);
    }
    /**
     * Sets the provenance property value. Who recorded the consent; null while none is recorded
     * @param value Value to set for the provenance property.
     */
    public void setProvenance(@jakarta.annotation.Nullable final EngagementTrackingProvenance value) {
        this.backingStore.set("provenance", value);
    }
    /**
     * Sets the state property value. The consent recorded, or `default` where none is
     * @param value Value to set for the state property.
     */
    public void setState(@jakarta.annotation.Nullable final EngagementTrackingReading value) {
        this.backingStore.set("state", value);
    }
    /**
     * Sets the updatedAt property value. When the consent last changed; null while none is recorded
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("updatedAt", value);
    }
}
