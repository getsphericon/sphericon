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
 * Request body for updating a draft Telegram broadcast
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UpdateTelegramBroadcastInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link UpdateTelegramBroadcastInput} and sets the default values.
     */
    public UpdateTelegramBroadcastInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link UpdateTelegramBroadcastInput}
     */
    @jakarta.annotation.Nonnull
    public static UpdateTelegramBroadcastInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new UpdateTelegramBroadcastInput();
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
     * Gets the channel property value. The broadcast&apos;s Channel, which an update cannot change: another is refused with 400
     * @return a {@link UpdateTelegramBroadcastInputChannel}
     */
    @jakarta.annotation.Nullable
    public UpdateTelegramBroadcastInputChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the content property value. What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content.
     * @return a {@link TelegramBroadcastContentInput}
     */
    @jakarta.annotation.Nullable
    public TelegramBroadcastContentInput getContent() {
        return this.backingStore.get("content");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(UpdateTelegramBroadcastInputChannel::forValue)); });
        deserializerMap.put("content", (n) -> { this.setContent(n.getObjectValue(TelegramBroadcastContentInput::createFromDiscriminatorValue)); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("segmentId", (n) -> { this.setSegmentId(n.getStringValue()); });
        deserializerMap.put("topicId", (n) -> { this.setTopicId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the integrationId property value. Sending integration, of the broadcast&apos;s Channel; null means the Channel&apos;s default. A change to an archived integration, or to one of another Channel, is refused with 400; the stored one written again is kept.
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getIntegrationId() {
        return this.backingStore.get("integrationId");
    }
    /**
     * Gets the name property value. Internal broadcast name
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the segmentId property value. The segment the broadcast goes to. A change to an archived segment is refused with 400; the stored one written again is kept, archived or not.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSegmentId() {
        return this.backingStore.get("segmentId");
    }
    /**
     * Gets the topicId property value. The topic the broadcast belongs to (ADR 0276), chosen while it is a draft; null removes it, omitted keeps it. An unknown or archived topic is refused with 400; the stored one written again is kept.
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
        writer.writeObjectValue("content", this.getContent());
        writer.writeObjectValue("integrationId", this.getIntegrationId());
        writer.writeStringValue("name", this.getName());
        writer.writeStringValue("segmentId", this.getSegmentId());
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
     * Sets the channel property value. The broadcast&apos;s Channel, which an update cannot change: another is refused with 400
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final UpdateTelegramBroadcastInputChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the content property value. What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content.
     * @param value Value to set for the content property.
     */
    public void setContent(@jakarta.annotation.Nullable final TelegramBroadcastContentInput value) {
        this.backingStore.set("content", value);
    }
    /**
     * Sets the integrationId property value. Sending integration, of the broadcast&apos;s Channel; null means the Channel&apos;s default. A change to an archived integration, or to one of another Channel, is refused with 400; the stored one written again is kept.
     * @param value Value to set for the integrationId property.
     */
    public void setIntegrationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("integrationId", value);
    }
    /**
     * Sets the name property value. Internal broadcast name
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the segmentId property value. The segment the broadcast goes to. A change to an archived segment is refused with 400; the stored one written again is kept, archived or not.
     * @param value Value to set for the segmentId property.
     */
    public void setSegmentId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("segmentId", value);
    }
    /**
     * Sets the topicId property value. The topic the broadcast belongs to (ADR 0276), chosen while it is a draft; null removes it, omitted keeps it. An unknown or archived topic is refused with 400; the stored one written again is kept.
     * @param value Value to set for the topicId property.
     */
    public void setTopicId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("topicId", value);
    }
}
