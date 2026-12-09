package com.sphericon.generated.models;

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
 * A test of the Contact&apos;s Engagement tracking consent on one Channel (ADR 0120), read live asrecorded, whatever the Workspace&apos;s default: on email the consent of its email address, on sms ofits phone, on telegram of its own chats, which read `denied` when any is denied, `granted` when ithas one and all are granted, and as none recorded otherwise. A Contact without a Destination onthe Channel has none recorded.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EngagementTrackingLeafInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EngagementTrackingLeafInput} and sets the default values.
     */
    public EngagementTrackingLeafInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EngagementTrackingLeafInput}
     */
    @jakarta.annotation.Nonnull
    public static EngagementTrackingLeafInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EngagementTrackingLeafInput();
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
     * Gets the channel property value. The Channel whose consent is tested
     * @return a {@link EngagementTrackingChannel}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(EngagementTrackingChannel::forValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(EngagementTrackingLeafInputKind::forValue)); });
        deserializerMap.put("test", (n) -> { this.setTest(n.getObjectValue(EngagementTrackingTestInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link EngagementTrackingLeafInputKind}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingLeafInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the test property value. What it asks of the consent
     * @return a {@link EngagementTrackingTestInput}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingTestInput getTest() {
        return this.backingStore.get("test");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("test", this.getTest());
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
     * Sets the channel property value. The Channel whose consent is tested
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final EngagementTrackingChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final EngagementTrackingLeafInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the test property value. What it asks of the consent
     * @param value Value to set for the test property.
     */
    public void setTest(@jakarta.annotation.Nullable final EngagementTrackingTestInput value) {
        this.backingStore.set("test", value);
    }
}
