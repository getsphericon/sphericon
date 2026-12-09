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
 * The answer to an Engagement tracking observation: what became of it, and the consent that stands after it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EngagementTrackingObservationResult implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EngagementTrackingObservationResult} and sets the default values.
     */
    public EngagementTrackingObservationResult() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EngagementTrackingObservationResult}
     */
    @jakarta.annotation.Nonnull
    public static EngagementTrackingObservationResult createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EngagementTrackingObservationResult();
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
     * Gets the consent property value. The Destination&apos;s consent after the observation
     * @return a {@link EngagementTrackingConsent}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingConsent getConsent() {
        return this.backingStore.get("consent");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("consent", (n) -> { this.setConsent(n.getObjectValue(EngagementTrackingConsent::createFromDiscriminatorValue)); });
        deserializerMap.put("outcome", (n) -> { this.setOutcome(n.getEnumValue(EngagementTrackingOutcome::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the outcome property value. Whether the observation set the consent
     * @return a {@link EngagementTrackingOutcome}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingOutcome getOutcome() {
        return this.backingStore.get("outcome");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("consent", this.getConsent());
        writer.writeEnumValue("outcome", this.getOutcome());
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
     * Sets the consent property value. The Destination&apos;s consent after the observation
     * @param value Value to set for the consent property.
     */
    public void setConsent(@jakarta.annotation.Nullable final EngagementTrackingConsent value) {
        this.backingStore.set("consent", value);
    }
    /**
     * Sets the outcome property value. Whether the observation set the consent
     * @param value Value to set for the outcome property.
     */
    public void setOutcome(@jakarta.annotation.Nullable final EngagementTrackingOutcome value) {
        this.backingStore.set("outcome", value);
    }
}
