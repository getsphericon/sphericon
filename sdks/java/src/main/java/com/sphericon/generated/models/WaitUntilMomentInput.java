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
 * Composed type wrapper for classes {@link WaitUntilDateInput}, {@link WaitUntilTimeOfDayInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WaitUntilMomentInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WaitUntilMomentInput} and sets the default values.
     */
    public WaitUntilMomentInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WaitUntilMomentInput}
     */
    @jakarta.annotation.Nonnull
    public static WaitUntilMomentInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final WaitUntilMomentInput result = new WaitUntilMomentInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("form");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("date".equalsIgnoreCase(mappingValue)) {
                result.setWaitUntilDateInput(new WaitUntilDateInput());
            } else if ("time_of_day".equalsIgnoreCase(mappingValue)) {
                result.setWaitUntilTimeOfDayInput(new WaitUntilTimeOfDayInput());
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
        if (this.getWaitUntilDateInput() != null) {
            return this.getWaitUntilDateInput().getFieldDeserializers();
        } else if (this.getWaitUntilTimeOfDayInput() != null) {
            return this.getWaitUntilTimeOfDayInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the WaitUntilDateInput property value. Composed type representation for type {@link WaitUntilDateInput}
     * @return a {@link WaitUntilDateInput}
     */
    @jakarta.annotation.Nullable
    public WaitUntilDateInput getWaitUntilDateInput() {
        return this.backingStore.get("waitUntilDateInput");
    }
    /**
     * Gets the WaitUntilTimeOfDayInput property value. Composed type representation for type {@link WaitUntilTimeOfDayInput}
     * @return a {@link WaitUntilTimeOfDayInput}
     */
    @jakarta.annotation.Nullable
    public WaitUntilTimeOfDayInput getWaitUntilTimeOfDayInput() {
        return this.backingStore.get("waitUntilTimeOfDayInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getWaitUntilDateInput() != null) {
            writer.writeObjectValue(null, this.getWaitUntilDateInput());
        } else if (this.getWaitUntilTimeOfDayInput() != null) {
            writer.writeObjectValue(null, this.getWaitUntilTimeOfDayInput());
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
     * Sets the WaitUntilDateInput property value. Composed type representation for type {@link WaitUntilDateInput}
     * @param value Value to set for the WaitUntilDateInput property.
     */
    public void setWaitUntilDateInput(@jakarta.annotation.Nullable final WaitUntilDateInput value) {
        this.backingStore.set("waitUntilDateInput", value);
    }
    /**
     * Sets the WaitUntilTimeOfDayInput property value. Composed type representation for type {@link WaitUntilTimeOfDayInput}
     * @param value Value to set for the WaitUntilTimeOfDayInput property.
     */
    public void setWaitUntilTimeOfDayInput(@jakarta.annotation.Nullable final WaitUntilTimeOfDayInput value) {
        this.backingStore.set("waitUntilTimeOfDayInput", value);
    }
}
