package com.sphericon.generated.models;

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
 * One Engagement tracking observation of a contact&apos;s Destination
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EngagementTrackingObservationInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EngagementTrackingObservationInput} and sets the default values.
     */
    public EngagementTrackingObservationInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EngagementTrackingObservationInput}
     */
    @jakarta.annotation.Nonnull
    public static EngagementTrackingObservationInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EngagementTrackingObservationInput();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("occurredAt", (n) -> { this.setOccurredAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("state", (n) -> { this.setState(n.getEnumValue(EngagementTrackingState::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the occurredAt property value. When the person gave or refused the consent; now when omitted. A grant may not be in the future; a refusal dated in the future is taken as now
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getOccurredAt() {
        return this.backingStore.get("occurredAt");
    }
    /**
     * Gets the state property value. Whether the person agreed to have their opens and clicks tracked, or refused
     * @return a {@link EngagementTrackingState}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingState getState() {
        return this.backingStore.get("state");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("occurredAt", this.getOccurredAt());
        writer.writeEnumValue("state", this.getState());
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
     * Sets the occurredAt property value. When the person gave or refused the consent; now when omitted. A grant may not be in the future; a refusal dated in the future is taken as now
     * @param value Value to set for the occurredAt property.
     */
    public void setOccurredAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("occurredAt", value);
    }
    /**
     * Sets the state property value. Whether the person agreed to have their opens and clicks tracked, or refused
     * @param value Value to set for the state property.
     */
    public void setState(@jakarta.annotation.Nullable final EngagementTrackingState value) {
        this.backingStore.set("state", value);
    }
}
