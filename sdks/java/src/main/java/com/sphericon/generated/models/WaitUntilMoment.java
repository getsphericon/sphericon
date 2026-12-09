package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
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
 * Composed type wrapper for classes {@link WaitUntilDate}, {@link WaitUntilTimeOfDay}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WaitUntilMoment implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WaitUntilMoment} and sets the default values.
     */
    public WaitUntilMoment() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WaitUntilMoment}
     */
    @jakarta.annotation.Nonnull
    public static WaitUntilMoment createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final WaitUntilMoment result = new WaitUntilMoment();
        final ParseNode mappingValueNode = parseNode.getChildNode("form");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("date".equalsIgnoreCase(mappingValue)) {
                result.setWaitUntilDate(new WaitUntilDate());
            } else if ("time_of_day".equalsIgnoreCase(mappingValue)) {
                result.setWaitUntilTimeOfDay(new WaitUntilTimeOfDay());
            }
        }
        return result;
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
        if (this.getWaitUntilDate() != null) {
            return this.getWaitUntilDate().getFieldDeserializers();
        } else if (this.getWaitUntilTimeOfDay() != null) {
            return this.getWaitUntilTimeOfDay().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the WaitUntilDate property value. Composed type representation for type {@link WaitUntilDate}
     * @return a {@link WaitUntilDate}
     */
    @jakarta.annotation.Nullable
    public WaitUntilDate getWaitUntilDate() {
        return this.backingStore.get("waitUntilDate");
    }
    /**
     * Gets the WaitUntilTimeOfDay property value. Composed type representation for type {@link WaitUntilTimeOfDay}
     * @return a {@link WaitUntilTimeOfDay}
     */
    @jakarta.annotation.Nullable
    public WaitUntilTimeOfDay getWaitUntilTimeOfDay() {
        return this.backingStore.get("waitUntilTimeOfDay");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getWaitUntilDate() != null) {
            writer.writeObjectValue(null, this.getWaitUntilDate());
        } else if (this.getWaitUntilTimeOfDay() != null) {
            writer.writeObjectValue(null, this.getWaitUntilTimeOfDay());
        }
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
     * Sets the WaitUntilDate property value. Composed type representation for type {@link WaitUntilDate}
     * @param value Value to set for the WaitUntilDate property.
     */
    public void setWaitUntilDate(@jakarta.annotation.Nullable final WaitUntilDate value) {
        this.backingStore.set("waitUntilDate", value);
    }
    /**
     * Sets the WaitUntilTimeOfDay property value. Composed type representation for type {@link WaitUntilTimeOfDay}
     * @param value Value to set for the WaitUntilTimeOfDay property.
     */
    public void setWaitUntilTimeOfDay(@jakarta.annotation.Nullable final WaitUntilTimeOfDay value) {
        this.backingStore.set("waitUntilTimeOfDay", value);
    }
}
