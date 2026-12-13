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
 * A Rule: a stateless reaction to an Event. When any of its Trigger events is recorded for aContact and its condition holds, its Actions run at once, in order. Its definition is versioned(ADR 0065): an edit writes the draft, and publishing, a separate send-class operation, makes itlive. Created Rules are inactive.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RuleResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RuleResource} and sets the default values.
     */
    public RuleResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RuleResource}
     */
    @jakarta.annotation.Nonnull
    public static RuleResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new RuleResource();
    }
    /**
     * Gets the activatedAt property value. When the Rule last became active by Publish. It acts only on Events recorded after it.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getActivatedAt() {
        return this.backingStore.get("activatedAt");
    }
    /**
     * Gets the activityState property value. Whether it acts: active reacts to Events, inactive acts on nothing
     * @return a {@link RuleActivityState}
     */
    @jakarta.annotation.Nullable
    public RuleActivityState getActivityState() {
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
     * Gets the discardedAt property value. When the Rule was deleted (discarded): it is kept with its Firings, read by id only, never fires and changes no more. Null while it is kept.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getDiscardedAt() {
        return this.backingStore.get("discardedAt");
    }
    /**
     * Gets the draft property value. Unpublished changes, the one version above live; null when there are none
     * @return a {@link RuleVersion}
     */
    @jakarta.annotation.Nullable
    public RuleVersion getDraft() {
        return this.backingStore.get("draft");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(10);
        deserializerMap.put("activatedAt", (n) -> { this.setActivatedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("activityState", (n) -> { this.setActivityState(n.getEnumValue(RuleActivityState::forValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("discardedAt", (n) -> { this.setDiscardedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("draft", (n) -> { this.setDraft(n.getObjectValue(RuleVersion::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("live", (n) -> { this.setLive(n.getObjectValue(RuleVersion::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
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
     * Gets the live property value. What the Rule does now; null until it is first published
     * @return a {@link RuleVersion}
     */
    @jakarta.annotation.Nullable
    public RuleVersion getLive() {
        return this.backingStore.get("live");
    }
    /**
     * Gets the name property value. Rule name
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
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
        writer.writeObjectValue("activatedAt", this.getActivatedAt());
        writer.writeEnumValue("activityState", this.getActivityState());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("discardedAt", this.getDiscardedAt());
        writer.writeObjectValue("draft", this.getDraft());
        writer.writeStringValue("id", this.getId());
        writer.writeObjectValue("live", this.getLive());
        writer.writeStringValue("name", this.getName());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeOffsetDateTimeValue("updatedAt", this.getUpdatedAt());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the activatedAt property value. When the Rule last became active by Publish. It acts only on Events recorded after it.
     * @param value Value to set for the activatedAt property.
     */
    public void setActivatedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("activatedAt", value);
    }
    /**
     * Sets the activityState property value. Whether it acts: active reacts to Events, inactive acts on nothing
     * @param value Value to set for the activityState property.
     */
    public void setActivityState(@jakarta.annotation.Nullable final RuleActivityState value) {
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
     * Sets the discardedAt property value. When the Rule was deleted (discarded): it is kept with its Firings, read by id only, never fires and changes no more. Null while it is kept.
     * @param value Value to set for the discardedAt property.
     */
    public void setDiscardedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("discardedAt", value);
    }
    /**
     * Sets the draft property value. Unpublished changes, the one version above live; null when there are none
     * @param value Value to set for the draft property.
     */
    public void setDraft(@jakarta.annotation.Nullable final RuleVersion value) {
        this.backingStore.set("draft", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the live property value. What the Rule does now; null until it is first published
     * @param value Value to set for the live property.
     */
    public void setLive(@jakarta.annotation.Nullable final RuleVersion value) {
        this.backingStore.set("live", value);
    }
    /**
     * Sets the name property value. Rule name
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it in `If-Match`; it is the answer&apos;s `ETag`
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
}
