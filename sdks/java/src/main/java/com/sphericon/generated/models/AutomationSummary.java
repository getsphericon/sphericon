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
 * An Automation in the list; its get answers the definitions
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationSummary implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationSummary} and sets the default values.
     */
    public AutomationSummary() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationSummary}
     */
    @jakarta.annotation.Nonnull
    public static AutomationSummary createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationSummary();
    }
    /**
     * Gets the activityState property value. Whether it acts: active enrolls Contacts, inactive enrolls nobody
     * @return a {@link AutomationActivityState}
     */
    @jakarta.annotation.Nullable
    public AutomationActivityState getActivityState() {
        return this.backingStore.get("activityState");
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
     * Gets the archivedAt property value. When the automation was archived; null while it is kept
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
     * Gets the createdAt property value. Creation timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(11);
        deserializerMap.put("activityState", (n) -> { this.setActivityState(n.getEnumValue(AutomationActivityState::forValue)); });
        deserializerMap.put("archivedAt", (n) -> { this.setArchivedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("hasDraft", (n) -> { this.setHasDraft(n.getBooleanValue()); });
        deserializerMap.put("hasLive", (n) -> { this.setHasLive(n.getBooleanValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("publicName", (n) -> { this.setPublicName(n.getStringValue()); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("topicId", (n) -> { this.setTopicId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the hasDraft property value. Whether it has unpublished changes
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getHasDraft() {
        return this.backingStore.get("hasDraft");
    }
    /**
     * Gets the hasLive property value. Whether it has a published version
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getHasLive() {
        return this.backingStore.get("hasLive");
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
     * Gets the name property value. Automation name
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the publicName property value. The name recipients see on their Preference page, or null when unset.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPublicName() {
        return this.backingStore.get("publicName");
    }
    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it in `If-Match`; it is the answer&apos;s `ETag`
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
    }
    /**
     * Gets the topicId property value. The topic it belongs to (ADR 0276); null for none. It is fixed once a marketing message of the automation was sent.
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
        writer.writeEnumValue("activityState", this.getActivityState());
        writer.writeObjectValue("archivedAt", this.getArchivedAt());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeBooleanValue("hasDraft", this.getHasDraft());
        writer.writeBooleanValue("hasLive", this.getHasLive());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("name", this.getName());
        writer.writeStringValue("publicName", this.getPublicName());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeObjectValue("topicId", this.getTopicId());
        writer.writeOffsetDateTimeValue("updatedAt", this.getUpdatedAt());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the activityState property value. Whether it acts: active enrolls Contacts, inactive enrolls nobody
     * @param value Value to set for the activityState property.
     */
    public void setActivityState(@jakarta.annotation.Nullable final AutomationActivityState value) {
        this.backingStore.set("activityState", value);
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the archivedAt property value. When the automation was archived; null while it is kept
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
     * Sets the createdAt property value. Creation timestamp
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the hasDraft property value. Whether it has unpublished changes
     * @param value Value to set for the hasDraft property.
     */
    public void setHasDraft(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("hasDraft", value);
    }
    /**
     * Sets the hasLive property value. Whether it has a published version
     * @param value Value to set for the hasLive property.
     */
    public void setHasLive(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("hasLive", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the name property value. Automation name
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the publicName property value. The name recipients see on their Preference page, or null when unset.
     * @param value Value to set for the publicName property.
     */
    public void setPublicName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("publicName", value);
    }
    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it in `If-Match`; it is the answer&apos;s `ETag`
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the topicId property value. The topic it belongs to (ADR 0276); null for none. It is fixed once a marketing message of the automation was sent.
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
