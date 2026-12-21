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
 * A broadcast of any Channel, as the list, its shared read and every operation every Channel sharesanswer it (ADR 0210): its Channel, its lifecycle and the figures every Channel reports, withoutits content, which `GET /&lt;channel&gt;-broadcasts/{broadcastId}` answers.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BroadcastSummary implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BroadcastSummary} and sets the default values.
     */
    public BroadcastSummary() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BroadcastSummary}
     */
    @jakarta.annotation.Nonnull
    public static BroadcastSummary createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new BroadcastSummary();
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
     * @return a {@link BroadcastChannel}
     */
    @jakarta.annotation.Nullable
    public BroadcastChannel getChannel() {
        return this.backingStore.get("channel");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(18);
        deserializerMap.put("archivedAt", (n) -> { this.setArchivedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(BroadcastChannel::forValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("failedAt", (n) -> { this.setFailedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("holdReason", (n) -> { this.setHoldReason(n.getEnumValue(HoldReason::forValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("recipients", (n) -> { this.setRecipients(n.getIntegerValue()); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("schedule", (n) -> { this.setSchedule(n.getObjectValue(BroadcastSchedule::createFromDiscriminatorValue)); });
        deserializerMap.put("segment", (n) -> { this.setSegment(n.getObjectValue(SegmentRef::createFromDiscriminatorValue)); });
        deserializerMap.put("segmentVersion", (n) -> { this.setSegmentVersion(n.getObjectValue(VersionNumber::createFromDiscriminatorValue)); });
        deserializerMap.put("sendState", (n) -> { this.setSendState(n.getEnumValue(BroadcastSendState::forValue)); });
        deserializerMap.put("sentAt", (n) -> { this.setSentAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("stats", (n) -> { this.setStats(n.getObjectValue(BroadcastFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("topicId", (n) -> { this.setTopicId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("unsent", (n) -> { this.setUnsent(n.getIntegerValue()); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the holdReason property value. Why sending is currently held, when it is
     * @return a {@link HoldReason}
     */
    @jakarta.annotation.Nullable
    public HoldReason getHoldReason() {
        return this.backingStore.get("holdReason");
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
     * Gets the recipients property value. The recipients the broadcast would take at the moment it was scheduled: its audience&apos;s contacts with a destination on its Channel that is neither suppressed nor unsubscribed (ADR 0149). Answered by Schedule only. It is the count at Schedule, not a promise: recipients are resolved at send time from the pinned segment version (ADR 0316).
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRecipients() {
        return this.backingStore.get("recipients");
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
     * Gets the segment property value. Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). Once the broadcast leaves draft it pins the segment&apos;s latest version (`segmentVersion`), which its recipients are resolved from. The name is the segment&apos;s own, current one (ADR 0316): a rename shows at once.
     * @return a {@link SegmentRef}
     */
    @jakarta.annotation.Nullable
    public SegmentRef getSegment() {
        return this.backingStore.get("segment");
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
     * Gets the stats property value. The delivery figures every Channel reports; the report adds the rest
     * @return a {@link BroadcastFigures}
     */
    @jakarta.annotation.Nullable
    public BroadcastFigures getStats() {
        return this.backingStore.get("stats");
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
     * Gets the unsent property value. The recipients Cancel left unsent: those with no message when it landed (ADR 0150). A message already handed to the provider goes out and is not counted. Answered by Cancel only.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUnsent() {
        return this.backingStore.get("unsent");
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
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("failedAt", this.getFailedAt());
        writer.writeEnumValue("holdReason", this.getHoldReason());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("name", this.getName());
        writer.writeIntegerValue("recipients", this.getRecipients());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeObjectValue("schedule", this.getSchedule());
        writer.writeObjectValue("segment", this.getSegment());
        writer.writeObjectValue("segmentVersion", this.getSegmentVersion());
        writer.writeEnumValue("sendState", this.getSendState());
        writer.writeObjectValue("sentAt", this.getSentAt());
        writer.writeObjectValue("stats", this.getStats());
        writer.writeObjectValue("topicId", this.getTopicId());
        writer.writeIntegerValue("unsent", this.getUnsent());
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
    public void setChannel(@jakarta.annotation.Nullable final BroadcastChannel value) {
        this.backingStore.set("channel", value);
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
     * Sets the holdReason property value. Why sending is currently held, when it is
     * @param value Value to set for the holdReason property.
     */
    public void setHoldReason(@jakarta.annotation.Nullable final HoldReason value) {
        this.backingStore.set("holdReason", value);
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
     * Sets the recipients property value. The recipients the broadcast would take at the moment it was scheduled: its audience&apos;s contacts with a destination on its Channel that is neither suppressed nor unsubscribed (ADR 0149). Answered by Schedule only. It is the count at Schedule, not a promise: recipients are resolved at send time from the pinned segment version (ADR 0316).
     * @param value Value to set for the recipients property.
     */
    public void setRecipients(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("recipients", value);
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
     * Sets the segment property value. Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). Once the broadcast leaves draft it pins the segment&apos;s latest version (`segmentVersion`), which its recipients are resolved from. The name is the segment&apos;s own, current one (ADR 0316): a rename shows at once.
     * @param value Value to set for the segment property.
     */
    public void setSegment(@jakarta.annotation.Nullable final SegmentRef value) {
        this.backingStore.set("segment", value);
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
     * Sets the stats property value. The delivery figures every Channel reports; the report adds the rest
     * @param value Value to set for the stats property.
     */
    public void setStats(@jakarta.annotation.Nullable final BroadcastFigures value) {
        this.backingStore.set("stats", value);
    }
    /**
     * Sets the topicId property value. The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast&apos;s email with an opt-out of all broadcasts, and the broadcast&apos;s unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content.
     * @param value Value to set for the topicId property.
     */
    public void setTopicId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("topicId", value);
    }
    /**
     * Sets the unsent property value. The recipients Cancel left unsent: those with no message when it landed (ADR 0150). A message already handed to the provider goes out and is not counted. Answered by Cancel only.
     * @param value Value to set for the unsent property.
     */
    public void setUnsent(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("unsent", value);
    }
    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
}
