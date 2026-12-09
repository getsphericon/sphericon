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
 * Composed type wrapper for classes {@link EngagementTrackingStateTest}, {@link PresenceTest}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EngagementTrackingTest implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EngagementTrackingTest} and sets the default values.
     */
    public EngagementTrackingTest() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EngagementTrackingTest}
     */
    @jakarta.annotation.Nonnull
    public static EngagementTrackingTest createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final EngagementTrackingTest result = new EngagementTrackingTest();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("text".equalsIgnoreCase(mappingValue)) {
                result.setEngagementTrackingStateTest(new EngagementTrackingStateTest());
            } else if ("presence".equalsIgnoreCase(mappingValue)) {
                result.setPresenceTest(new PresenceTest());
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
     * Gets the EngagementTrackingStateTest property value. Composed type representation for type {@link EngagementTrackingStateTest}
     * @return a {@link EngagementTrackingStateTest}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingStateTest getEngagementTrackingStateTest() {
        return this.backingStore.get("engagementTrackingStateTest");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getEngagementTrackingStateTest() != null) {
            return this.getEngagementTrackingStateTest().getFieldDeserializers();
        } else if (this.getPresenceTest() != null) {
            return this.getPresenceTest().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the PresenceTest property value. Composed type representation for type {@link PresenceTest}
     * @return a {@link PresenceTest}
     */
    @jakarta.annotation.Nullable
    public PresenceTest getPresenceTest() {
        return this.backingStore.get("presenceTest");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getEngagementTrackingStateTest() != null) {
            writer.writeObjectValue(null, this.getEngagementTrackingStateTest());
        } else if (this.getPresenceTest() != null) {
            writer.writeObjectValue(null, this.getPresenceTest());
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
     * Sets the EngagementTrackingStateTest property value. Composed type representation for type {@link EngagementTrackingStateTest}
     * @param value Value to set for the EngagementTrackingStateTest property.
     */
    public void setEngagementTrackingStateTest(@jakarta.annotation.Nullable final EngagementTrackingStateTest value) {
        this.backingStore.set("engagementTrackingStateTest", value);
    }
    /**
     * Sets the PresenceTest property value. Composed type representation for type {@link PresenceTest}
     * @param value Value to set for the PresenceTest property.
     */
    public void setPresenceTest(@jakarta.annotation.Nullable final PresenceTest value) {
        this.backingStore.set("presenceTest", value);
    }
}
