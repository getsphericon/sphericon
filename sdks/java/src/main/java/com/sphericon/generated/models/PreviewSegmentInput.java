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
 * Request body for previewing a condition&apos;s segment
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PreviewSegmentInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link PreviewSegmentInput} and sets the default values.
     */
    public PreviewSegmentInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link PreviewSegmentInput}
     */
    @jakarta.annotation.Nonnull
    public static PreviewSegmentInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new PreviewSegmentInput();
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
     * Gets the channel property value. The Channel of a Broadcast the audience is asked for (ADR 0149). When given, the result alsocounts the recipients the Broadcast would take now.
     * @return a {@link BroadcastChannel}
     */
    @jakarta.annotation.Nullable
    public BroadcastChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the condition property value. Condition; absent means all contacts
     * @return a {@link SegmentConditionInput}
     */
    @jakarta.annotation.Nullable
    public SegmentConditionInput getCondition() {
        return this.backingStore.get("condition");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(BroadcastChannel::forValue)); });
        deserializerMap.put("condition", (n) -> { this.setCondition(n.getObjectValue(SegmentConditionInput::createFromDiscriminatorValue)); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("topicId", (n) -> { this.setTopicId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the integrationId property value. The Integration the Broadcast routes through; null or absent is the Channel&apos;s default. Only read with a channel
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getIntegrationId() {
        return this.backingStore.get("integrationId");
    }
    /**
     * Gets the topicId property value. The Topic of the Broadcast (ADR 0276); null or absent is none. Only read with a channel: on emailand Telegram the recipients leave out the contacts who left the Topic, as the Broadcast&apos;s ownaudience does, and SMS is Channel-wide, so the Topic changes nothing there.
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getTopicId() {
        return this.backingStore.get("topicId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("condition", this.getCondition());
        writer.writeObjectValue("integrationId", this.getIntegrationId());
        writer.writeObjectValue("topicId", this.getTopicId());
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
     * Sets the channel property value. The Channel of a Broadcast the audience is asked for (ADR 0149). When given, the result alsocounts the recipients the Broadcast would take now.
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final BroadcastChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the condition property value. Condition; absent means all contacts
     * @param value Value to set for the condition property.
     */
    public void setCondition(@jakarta.annotation.Nullable final SegmentConditionInput value) {
        this.backingStore.set("condition", value);
    }
    /**
     * Sets the integrationId property value. The Integration the Broadcast routes through; null or absent is the Channel&apos;s default. Only read with a channel
     * @param value Value to set for the integrationId property.
     */
    public void setIntegrationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("integrationId", value);
    }
    /**
     * Sets the topicId property value. The Topic of the Broadcast (ADR 0276); null or absent is none. Only read with a channel: on emailand Telegram the recipients leave out the contacts who left the Topic, as the Broadcast&apos;s ownaudience does, and SMS is Channel-wide, so the Topic changes nothing there.
     * @param value Value to set for the topicId property.
     */
    public void setTopicId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("topicId", value);
    }
}
