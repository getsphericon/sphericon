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
 * Composed type wrapper for classes {@link EngagementTrackingStateTestInput}, {@link PresenceTestInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EngagementTrackingTestInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EngagementTrackingTestInput} and sets the default values.
     */
    public EngagementTrackingTestInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EngagementTrackingTestInput}
     */
    @jakarta.annotation.Nonnull
    public static EngagementTrackingTestInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final EngagementTrackingTestInput result = new EngagementTrackingTestInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("text".equalsIgnoreCase(mappingValue)) {
                result.setEngagementTrackingStateTestInput(new EngagementTrackingStateTestInput());
            } else if ("presence".equalsIgnoreCase(mappingValue)) {
                result.setPresenceTestInput(new PresenceTestInput());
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
     * Gets the EngagementTrackingStateTestInput property value. Composed type representation for type {@link EngagementTrackingStateTestInput}
     * @return a {@link EngagementTrackingStateTestInput}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingStateTestInput getEngagementTrackingStateTestInput() {
        return this.backingStore.get("engagementTrackingStateTestInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getEngagementTrackingStateTestInput() != null) {
            return this.getEngagementTrackingStateTestInput().getFieldDeserializers();
        } else if (this.getPresenceTestInput() != null) {
            return this.getPresenceTestInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the PresenceTestInput property value. Composed type representation for type {@link PresenceTestInput}
     * @return a {@link PresenceTestInput}
     */
    @jakarta.annotation.Nullable
    public PresenceTestInput getPresenceTestInput() {
        return this.backingStore.get("presenceTestInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getEngagementTrackingStateTestInput() != null) {
            writer.writeObjectValue(null, this.getEngagementTrackingStateTestInput());
        } else if (this.getPresenceTestInput() != null) {
            writer.writeObjectValue(null, this.getPresenceTestInput());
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
     * Sets the EngagementTrackingStateTestInput property value. Composed type representation for type {@link EngagementTrackingStateTestInput}
     * @param value Value to set for the EngagementTrackingStateTestInput property.
     */
    public void setEngagementTrackingStateTestInput(@jakarta.annotation.Nullable final EngagementTrackingStateTestInput value) {
        this.backingStore.set("engagementTrackingStateTestInput", value);
    }
    /**
     * Sets the PresenceTestInput property value. Composed type representation for type {@link PresenceTestInput}
     * @param value Value to set for the PresenceTestInput property.
     */
    public void setPresenceTestInput(@jakarta.annotation.Nullable final PresenceTestInput value) {
        this.backingStore.set("presenceTestInput", value);
    }
}
