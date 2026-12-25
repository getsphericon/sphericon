package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * An Engagement tracking consent as it is recorded (ADR 0120): the row the lookup and the Workspace&apos;s default read
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EngagementTrackingConsentResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EngagementTrackingConsentResource} and sets the default values.
     */
    public EngagementTrackingConsentResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EngagementTrackingConsentResource}
     */
    @jakarta.annotation.Nonnull
    public static EngagementTrackingConsentResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EngagementTrackingConsentResource();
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
     * Gets the channel property value. The Channel the consent is on
     * @return a {@link EngagementTrackingChannel}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the createdAt property value. When the consent was first recorded
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("capturedGrant", (n) -> { this.setCapturedGrant(n.getBooleanValue()); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(EngagementTrackingChannel::forValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("provenance", (n) -> { this.setProvenance(n.getEnumValue(EngagementTrackingProvenance::forValue)); });
        deserializerMap.put("state", (n) -> { this.setState(n.getEnumValue(EngagementTrackingState::forValue)); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. Unique identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the provenance property value. Who recorded the consent
     * @return a {@link EngagementTrackingProvenance}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingProvenance getProvenance() {
        return this.backingStore.get("provenance");
    }
    /**
     * Gets the state property value. Whether the Destination agreed to be tracked
     * @return a {@link EngagementTrackingState}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingState getState() {
        return this.backingStore.get("state");
    }
    /**
     * Gets the updatedAt property value. When the consent last changed
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getUpdatedAt() {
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
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeStringValue("destination", this.getDestination());
        writer.writeStringValue("id", this.getId());
        writer.writeEnumValue("provenance", this.getProvenance());
        writer.writeEnumValue("state", this.getState());
        writer.writeOffsetDateTimeValue("updatedAt", this.getUpdatedAt());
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
     * Sets the channel property value. The Channel the consent is on
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final EngagementTrackingChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the createdAt property value. When the consent was first recorded
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the destination property value. Normalized destination: the lower-cased email address on `email`, the number in E.164 on `sms`, the Telegram user id on `telegram`
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the provenance property value. Who recorded the consent
     * @param value Value to set for the provenance property.
     */
    public void setProvenance(@jakarta.annotation.Nullable final EngagementTrackingProvenance value) {
        this.backingStore.set("provenance", value);
    }
    /**
     * Sets the state property value. Whether the Destination agreed to be tracked
     * @param value Value to set for the state property.
     */
    public void setState(@jakarta.annotation.Nullable final EngagementTrackingState value) {
        this.backingStore.set("state", value);
    }
    /**
     * Sets the updatedAt property value. When the consent last changed
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
}
