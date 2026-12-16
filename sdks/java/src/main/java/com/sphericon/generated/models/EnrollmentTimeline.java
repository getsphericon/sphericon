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
 * An Enrollment&apos;s recorded path and final state.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EnrollmentTimeline implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EnrollmentTimeline} and sets the default values.
     */
    public EnrollmentTimeline() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EnrollmentTimeline}
     */
    @jakarta.annotation.Nonnull
    public static EnrollmentTimeline createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EnrollmentTimeline();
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
     * Gets the endedAt property value. The endedAt property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getEndedAt() {
        return this.backingStore.get("endedAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("endedAt", (n) -> { this.setEndedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("keyValue", (n) -> { this.setKeyValue(n.getStringValue()); });
        deserializerMap.put("progressState", (n) -> { this.setProgressState(n.getEnumValue(EnrollmentProgressState::forValue)); });
        deserializerMap.put("timeline", (n) -> { this.setTimeline(n.getCollectionOfObjectValues(EnrollmentTimelineStep::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the keyValue property value. The keyValue property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getKeyValue() {
        return this.backingStore.get("keyValue");
    }
    /**
     * Gets the progressState property value. Where a Contact is in an Automation
     * @return a {@link EnrollmentProgressState}
     */
    @jakarta.annotation.Nullable
    public EnrollmentProgressState getProgressState() {
        return this.backingStore.get("progressState");
    }
    /**
     * Gets the timeline property value. The timeline property
     * @return a {@link java.util.List<EnrollmentTimelineStep>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<EnrollmentTimelineStep> getTimeline() {
        return this.backingStore.get("timeline");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeOffsetDateTimeValue("endedAt", this.getEndedAt());
        writer.writeStringValue("keyValue", this.getKeyValue());
        writer.writeEnumValue("progressState", this.getProgressState());
        writer.writeCollectionOfObjectValues("timeline", this.getTimeline());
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
     * Sets the endedAt property value. The endedAt property
     * @param value Value to set for the endedAt property.
     */
    public void setEndedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("endedAt", value);
    }
    /**
     * Sets the keyValue property value. The keyValue property
     * @param value Value to set for the keyValue property.
     */
    public void setKeyValue(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("keyValue", value);
    }
    /**
     * Sets the progressState property value. Where a Contact is in an Automation
     * @param value Value to set for the progressState property.
     */
    public void setProgressState(@jakarta.annotation.Nullable final EnrollmentProgressState value) {
        this.backingStore.set("progressState", value);
    }
    /**
     * Sets the timeline property value. The timeline property
     * @param value Value to set for the timeline property.
     */
    public void setTimeline(@jakarta.annotation.Nullable final java.util.List<EnrollmentTimelineStep> value) {
        this.backingStore.set("timeline", value);
    }
}
