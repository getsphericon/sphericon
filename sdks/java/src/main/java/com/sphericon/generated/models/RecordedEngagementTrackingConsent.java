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
 * The answer to recording an Engagement tracking consent: what became of the observation and the consent that stands after it, with the id the consent is read by
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RecordedEngagementTrackingConsent implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RecordedEngagementTrackingConsent} and sets the default values.
     */
    public RecordedEngagementTrackingConsent() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RecordedEngagementTrackingConsent}
     */
    @jakarta.annotation.Nonnull
    public static RecordedEngagementTrackingConsent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new RecordedEngagementTrackingConsent();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("consent", (n) -> { this.setConsent(n.getObjectValue(EngagementTrackingConsent::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("outcome", (n) -> { this.setOutcome(n.getEnumValue(EngagementTrackingOutcome::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The id of the consent that stands, read at the `Location` of the answer
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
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
        writer.writeStringValue("id", this.getId());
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
     * Sets the id property value. The id of the consent that stands, read at the `Location` of the answer
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the outcome property value. Whether the observation set the consent
     * @param value Value to set for the outcome property.
     */
    public void setOutcome(@jakarta.annotation.Nullable final EngagementTrackingOutcome value) {
        this.backingStore.set("outcome", value);
    }
}
