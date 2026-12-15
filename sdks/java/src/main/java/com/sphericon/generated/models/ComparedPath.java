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
import java.util.UUID;
/**
 * One side of a comparison: a path, its counted samples, how many of them succeeded and thefigure&apos;s value over them
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ComparedPath implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ComparedPath} and sets the default values.
     */
    public ComparedPath() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ComparedPath}
     */
    @jakarta.annotation.Nonnull
    public static ComparedPath createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ComparedPath();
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
     * Gets the count property value. Counted samples: for the goal rate, the enrollments that left the Split at least the Conversion window ago
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCount() {
        return this.backingStore.get("count");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("count", (n) -> { this.setCount(n.getIntegerValue()); });
        deserializerMap.put("pathId", (n) -> { this.setPathId(n.getUUIDValue()); });
        deserializerMap.put("successes", (n) -> { this.setSuccesses(n.getIntegerValue()); });
        deserializerMap.put("value", (n) -> { this.setValue(n.getDoubleValue()); });
        return deserializerMap;
    }
    /**
     * Gets the pathId property value. The path&apos;s id, the same in every version that has it
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getPathId() {
        return this.backingStore.get("pathId");
    }
    /**
     * Gets the successes property value. Samples that succeeded: conversions, clicked messages or credited orders
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSuccesses() {
        return this.backingStore.get("successes");
    }
    /**
     * Gets the value property value. The figure&apos;s value over the samples: a rate in [0,1], or revenue per message in the minor unit of the Reporting currency
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getValue() {
        return this.backingStore.get("value");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("count", this.getCount());
        writer.writeUUIDValue("pathId", this.getPathId());
        writer.writeIntegerValue("successes", this.getSuccesses());
        writer.writeDoubleValue("value", this.getValue());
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
     * Sets the count property value. Counted samples: for the goal rate, the enrollments that left the Split at least the Conversion window ago
     * @param value Value to set for the count property.
     */
    public void setCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("count", value);
    }
    /**
     * Sets the pathId property value. The path&apos;s id, the same in every version that has it
     * @param value Value to set for the pathId property.
     */
    public void setPathId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("pathId", value);
    }
    /**
     * Sets the successes property value. Samples that succeeded: conversions, clicked messages or credited orders
     * @param value Value to set for the successes property.
     */
    public void setSuccesses(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("successes", value);
    }
    /**
     * Sets the value property value. The figure&apos;s value over the samples: a rate in [0,1], or revenue per message in the minor unit of the Reporting currency
     * @param value Value to set for the value property.
     */
    public void setValue(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("value", value);
    }
}
