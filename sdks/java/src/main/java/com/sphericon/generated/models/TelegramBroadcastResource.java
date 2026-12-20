package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * A Telegram broadcast
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TelegramBroadcastResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TelegramBroadcastResource} and sets the default values.
     */
    public TelegramBroadcastResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TelegramBroadcastResource}
     */
    @jakarta.annotation.Nonnull
    public static TelegramBroadcastResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TelegramBroadcastResource();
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
     * Gets the archivedAt property value. When the broadcast was archived; null while it is kept. An archived broadcast is read-only until it is unarchived.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getArchivedAt() {
        return this.backingStore.get("archivedAt");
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
     * Gets the channel property value. The Channel the broadcast sends on, fixed when it was created
     * @return a {@link TelegramBroadcastResourceChannel}
     */
    @jakarta.annotation.Nullable
    public TelegramBroadcastResourceChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the content property value. What the broadcast says, in the shape of its Channel
     * @return a {@link TelegramBroadcastContent}
     */
    @jakarta.annotation.Nullable
    public TelegramBroadcastContent getContent() {
        return this.backingStore.get("content");
    }
    /**
     * Gets the createdAt property value. Creation timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the failedAt property value. When the broadcast failed
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getFailedAt() {
        return this.backingStore.get("failedAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(15);
        deserializerMap.put("archivedAt", (n) -> { this.setArchivedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(TelegramBroadcastResourceChannel::forValue)); });
        deserializerMap.put("content", (n) -> { this.setContent(n.getObjectValue(TelegramBroadcastContent::createFromDiscriminatorValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("failedAt", (n) -> { this.setFailedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("schedule", (n) -> { this.setSchedule(n.getObjectValue(BroadcastSchedule::createFromDiscriminatorValue)); });
        deserializerMap.put("segmentId", (n) -> { this.setSegmentId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("segmentVersion", (n) -> { this.setSegmentVersion(n.getObjectValue(VersionNumber::createFromDiscriminatorValue)); });
        deserializerMap.put("sendState", (n) -> { this.setSendState(n.getEnumValue(BroadcastSendState::forValue)); });
        deserializerMap.put("sentAt", (n) -> { this.setSentAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("topicId", (n) -> { this.setTopicId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. Unique identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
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
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119): an update, a change of its segment and Schedule name it
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
    }
    /**
     * Gets the schedule property value. When the broadcast is scheduled to send, or null while it is not scheduled
     * @return a {@link BroadcastSchedule}
     */
    @jakarta.annotation.Nullable
    public BroadcastSchedule getSchedule() {
        return this.backingStore.get("schedule");
    }
    /**
     * Gets the segmentId property value. Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). All contacts is a segment whose condition is empty. Once the broadcast leaves draft it pins the segment&apos;s latest version (`segmentVersion`), which its recipients are resolved from.
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getSegmentId() {
        return this.backingStore.get("segmentId");
    }
    /**
     * Gets the segmentVersion property value. The version of its segment the broadcast pinned when it was last scheduled or sent (ADR 0316): its recipients are resolved from that version&apos;s condition, so a later edit of the segment changes nothing for it. Null on a draft, which follows the segment&apos;s latest version; Unschedule and Cancel to draft drop the pin, and Schedule again, on a scheduled broadcast too, pins the then latest one
     * @return a {@link VersionNumber}
     */
    @jakarta.annotation.Nullable
    public VersionNumber getSegmentVersion() {
        return this.backingStore.get("segmentVersion");
    }
    /**
     * Gets the sendState property value. Where the broadcast is in its sending. Broadcasts created here are always drafts.
     * @return a {@link BroadcastSendState}
     */
    @jakarta.annotation.Nullable
    public BroadcastSendState getSendState() {
        return this.backingStore.get("sendState");
    }
    /**
     * Gets the sentAt property value. When the broadcast finished sending
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getSentAt() {
        return this.backingStore.get("sentAt");
    }
    /**
     * Gets the topicId property value. The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast&apos;s email with an opt-out of all broadcasts, and the broadcast&apos;s unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content.
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getTopicId() {
        return this.backingStore.get("topicId");
    }
    /**
     * Gets the updatedAt property value. Last update timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getUpdatedAt() {
        return this.backingStore.get("updatedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("archivedAt", this.getArchivedAt());
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("content", this.getContent());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("failedAt", this.getFailedAt());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("name", this.getName());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeObjectValue("schedule", this.getSchedule());
        writer.writeObjectValue("segmentId", this.getSegmentId());
        writer.writeObjectValue("segmentVersion", this.getSegmentVersion());
        writer.writeEnumValue("sendState", this.getSendState());
        writer.writeObjectValue("sentAt", this.getSentAt());
        writer.writeObjectValue("topicId", this.getTopicId());
        writer.writeOffsetDateTimeValue("updatedAt", this.getUpdatedAt());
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
     * Sets the archivedAt property value. When the broadcast was archived; null while it is kept. An archived broadcast is read-only until it is unarchived.
     * @param value Value to set for the archivedAt property.
     */
    public void setArchivedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("archivedAt", value);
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
     * Sets the channel property value. The Channel the broadcast sends on, fixed when it was created
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final TelegramBroadcastResourceChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the content property value. What the broadcast says, in the shape of its Channel
     * @param value Value to set for the content property.
     */
    public void setContent(@jakarta.annotation.Nullable final TelegramBroadcastContent value) {
        this.backingStore.set("content", value);
    }
    /**
     * Sets the createdAt property value. Creation timestamp
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the failedAt property value. When the broadcast failed
     * @param value Value to set for the failedAt property.
     */
    public void setFailedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("failedAt", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the name property value. Internal broadcast name
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119): an update, a change of its segment and Schedule name it
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the schedule property value. When the broadcast is scheduled to send, or null while it is not scheduled
     * @param value Value to set for the schedule property.
     */
    public void setSchedule(@jakarta.annotation.Nullable final BroadcastSchedule value) {
        this.backingStore.set("schedule", value);
    }
    /**
     * Sets the segmentId property value. Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). All contacts is a segment whose condition is empty. Once the broadcast leaves draft it pins the segment&apos;s latest version (`segmentVersion`), which its recipients are resolved from.
     * @param value Value to set for the segmentId property.
     */
    public void setSegmentId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("segmentId", value);
    }
    /**
     * Sets the segmentVersion property value. The version of its segment the broadcast pinned when it was last scheduled or sent (ADR 0316): its recipients are resolved from that version&apos;s condition, so a later edit of the segment changes nothing for it. Null on a draft, which follows the segment&apos;s latest version; Unschedule and Cancel to draft drop the pin, and Schedule again, on a scheduled broadcast too, pins the then latest one
     * @param value Value to set for the segmentVersion property.
     */
    public void setSegmentVersion(@jakarta.annotation.Nullable final VersionNumber value) {
        this.backingStore.set("segmentVersion", value);
    }
    /**
     * Sets the sendState property value. Where the broadcast is in its sending. Broadcasts created here are always drafts.
     * @param value Value to set for the sendState property.
     */
    public void setSendState(@jakarta.annotation.Nullable final BroadcastSendState value) {
        this.backingStore.set("sendState", value);
    }
    /**
     * Sets the sentAt property value. When the broadcast finished sending
     * @param value Value to set for the sentAt property.
     */
    public void setSentAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("sentAt", value);
    }
    /**
     * Sets the topicId property value. The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast&apos;s email with an opt-out of all broadcasts, and the broadcast&apos;s unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content.
     * @param value Value to set for the topicId property.
     */
    public void setTopicId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("topicId", value);
    }
    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
}
