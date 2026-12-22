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
 * An effective transition in the Workspace&apos;s Suppression registry.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SuppressionWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SuppressionWebhookData} and sets the default values.
     */
    public SuppressionWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SuppressionWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static SuppressionWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SuppressionWebhookData();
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
     * Gets the channel property value. A Channel a destination can be suppressed on
     * @return a {@link SuppressionChannel}
     */
    @jakarta.annotation.Nullable
    public SuppressionChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(SuppressionChannel::forValue)); });
        deserializerMap.put("origin", (n) -> { this.setOrigin(n.getEnumValue(SuppressionOrigin::forValue)); });
        deserializerMap.put("reason", (n) -> { this.setReason(n.getEnumValue(SuppressionReason::forValue)); });
        deserializerMap.put("suppressionId", (n) -> { this.setSuppressionId(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the origin property value. Who or what caused this transition.
     * @return a {@link SuppressionOrigin}
     */
    @jakarta.annotation.Nullable
    public SuppressionOrigin getOrigin() {
        return this.backingStore.get("origin");
    }
    /**
     * Gets the reason property value. Why a destination is on the suppression (do-not-send) list. An Unsubscribe is not asuppression: it is a separate, per-source opt-out.
     * @return a {@link SuppressionReason}
     */
    @jakarta.annotation.Nullable
    public SuppressionReason getReason() {
        return this.backingStore.get("reason");
    }
    /**
     * Gets the suppressionId property value. Shared by the addition and lift, including when the lift arrives first.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSuppressionId() {
        return this.backingStore.get("suppressionId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeEnumValue("origin", this.getOrigin());
        writer.writeEnumValue("reason", this.getReason());
        writer.writeStringValue("suppressionId", this.getSuppressionId());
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
     * Sets the channel property value. A Channel a destination can be suppressed on
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final SuppressionChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the origin property value. Who or what caused this transition.
     * @param value Value to set for the origin property.
     */
    public void setOrigin(@jakarta.annotation.Nullable final SuppressionOrigin value) {
        this.backingStore.set("origin", value);
    }
    /**
     * Sets the reason property value. Why a destination is on the suppression (do-not-send) list. An Unsubscribe is not asuppression: it is a separate, per-source opt-out.
     * @param value Value to set for the reason property.
     */
    public void setReason(@jakarta.annotation.Nullable final SuppressionReason value) {
        this.backingStore.set("reason", value);
    }
    /**
     * Sets the suppressionId property value. Shared by the addition and lift, including when the lift arrives first.
     * @param value Value to set for the suppressionId property.
     */
    public void setSuppressionId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("suppressionId", value);
    }
}
