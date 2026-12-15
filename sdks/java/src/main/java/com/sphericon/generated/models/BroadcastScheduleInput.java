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
 * Composed type wrapper for classes {@link LocalTimeScheduleInput}, {@link MomentScheduleInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BroadcastScheduleInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BroadcastScheduleInput} and sets the default values.
     */
    public BroadcastScheduleInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BroadcastScheduleInput}
     */
    @jakarta.annotation.Nonnull
    public static BroadcastScheduleInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final BroadcastScheduleInput result = new BroadcastScheduleInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("localTime".equalsIgnoreCase(mappingValue)) {
                result.setLocalTimeScheduleInput(new LocalTimeScheduleInput());
            } else if ("moment".equalsIgnoreCase(mappingValue)) {
                result.setMomentScheduleInput(new MomentScheduleInput());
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
        if (this.getLocalTimeScheduleInput() != null) {
            return this.getLocalTimeScheduleInput().getFieldDeserializers();
        } else if (this.getMomentScheduleInput() != null) {
            return this.getMomentScheduleInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the LocalTimeScheduleInput property value. Composed type representation for type {@link LocalTimeScheduleInput}
     * @return a {@link LocalTimeScheduleInput}
     */
    @jakarta.annotation.Nullable
    public LocalTimeScheduleInput getLocalTimeScheduleInput() {
        return this.backingStore.get("localTimeScheduleInput");
    }
    /**
     * Gets the MomentScheduleInput property value. Composed type representation for type {@link MomentScheduleInput}
     * @return a {@link MomentScheduleInput}
     */
    @jakarta.annotation.Nullable
    public MomentScheduleInput getMomentScheduleInput() {
        return this.backingStore.get("momentScheduleInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getLocalTimeScheduleInput() != null) {
            writer.writeObjectValue(null, this.getLocalTimeScheduleInput());
        } else if (this.getMomentScheduleInput() != null) {
            writer.writeObjectValue(null, this.getMomentScheduleInput());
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
     * Sets the LocalTimeScheduleInput property value. Composed type representation for type {@link LocalTimeScheduleInput}
     * @param value Value to set for the LocalTimeScheduleInput property.
     */
    public void setLocalTimeScheduleInput(@jakarta.annotation.Nullable final LocalTimeScheduleInput value) {
        this.backingStore.set("localTimeScheduleInput", value);
    }
    /**
     * Sets the MomentScheduleInput property value. Composed type representation for type {@link MomentScheduleInput}
     * @param value Value to set for the MomentScheduleInput property.
     */
    public void setMomentScheduleInput(@jakarta.annotation.Nullable final MomentScheduleInput value) {
        this.backingStore.set("momentScheduleInput", value);
    }
}
