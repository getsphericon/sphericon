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
 * The Provider limit as enforced
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ProviderLimitStatus implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ProviderLimitStatus} and sets the default values.
     */
    public ProviderLimitStatus() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ProviderLimitStatus}
     */
    @jakarta.annotation.Nonnull
    public static ProviderLimitStatus createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ProviderLimitStatus();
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("perDay", (n) -> { this.setPerDay(n.getObjectValue(ProviderLimitValue::createFromDiscriminatorValue)); });
        deserializerMap.put("perSecond", (n) -> { this.setPerSecond(n.getObjectValue(ProviderLimitValue::createFromDiscriminatorValue)); });
        deserializerMap.put("sentLast24h", (n) -> { this.setSentLast24h(n.getIntegerValue()); });
        deserializerMap.put("warnings", (n) -> { this.setWarnings(n.getCollectionOfEnumValues(ProviderLimitWarning::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the perDay property value. Most messages per rolling 24 hours
     * @return a {@link ProviderLimitValue}
     */
    @jakarta.annotation.Nullable
    public ProviderLimitValue getPerDay() {
        return this.backingStore.get("perDay");
    }
    /**
     * Gets the perSecond property value. Most messages per second
     * @return a {@link ProviderLimitValue}
     */
    @jakarta.annotation.Nullable
    public ProviderLimitValue getPerSecond() {
        return this.backingStore.get("perSecond");
    }
    /**
     * Gets the sentLast24h property value. Messages sent through the Connection over the last 24 hours, by every Integration through it: what the provider&apos;s own quota counts
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSentLast24h() {
        return this.backingStore.get("sentLast24h");
    }
    /**
     * Gets the warnings property value. Reasons to review the limit; empty when there is nothing to flag
     * @return a {@link java.util.List<ProviderLimitWarning>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ProviderLimitWarning> getWarnings() {
        return this.backingStore.get("warnings");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("perDay", this.getPerDay());
        writer.writeObjectValue("perSecond", this.getPerSecond());
        writer.writeIntegerValue("sentLast24h", this.getSentLast24h());
        writer.writeCollectionOfEnumValues("warnings", this.getWarnings());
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
     * Sets the perDay property value. Most messages per rolling 24 hours
     * @param value Value to set for the perDay property.
     */
    public void setPerDay(@jakarta.annotation.Nullable final ProviderLimitValue value) {
        this.backingStore.set("perDay", value);
    }
    /**
     * Sets the perSecond property value. Most messages per second
     * @param value Value to set for the perSecond property.
     */
    public void setPerSecond(@jakarta.annotation.Nullable final ProviderLimitValue value) {
        this.backingStore.set("perSecond", value);
    }
    /**
     * Sets the sentLast24h property value. Messages sent through the Connection over the last 24 hours, by every Integration through it: what the provider&apos;s own quota counts
     * @param value Value to set for the sentLast24h property.
     */
    public void setSentLast24h(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("sentLast24h", value);
    }
    /**
     * Sets the warnings property value. Reasons to review the limit; empty when there is nothing to flag
     * @param value Value to set for the warnings property.
     */
    public void setWarnings(@jakarta.annotation.Nullable final java.util.List<ProviderLimitWarning> value) {
        this.backingStore.set("warnings", value);
    }
}
