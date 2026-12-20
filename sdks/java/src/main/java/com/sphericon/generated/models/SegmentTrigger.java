package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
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
 * A Trigger that enrolls a Contact when it enters a saved Segment (ADR 0303, ADR 0316). It keeps no copy of the segment: the live version observes the segment version it pinned at Publish, and a draft follows the segment&apos;s latest version.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SegmentTrigger implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SegmentTrigger} and sets the default values.
     */
    public SegmentTrigger() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SegmentTrigger}
     */
    @jakarta.annotation.Nonnull
    public static SegmentTrigger createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SegmentTrigger();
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
     * Gets the cooldownHours property value. The least time, in whole hours, from the beginning of a contact&apos;s previous enrollment in anautomation to the beginning of the next, under the `again` entry policy: at least one hour
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCooldownHours() {
        return this.backingStore.get("cooldownHours");
    }
    /**
     * Gets the entryPolicy property value. Whether an automation enrolls a contact again (ADR 0127): `once` enrolls a contact at most once,ever; `again` enrolls it again once its previous enrollment ended, however it ended, and thecooldown from that enrollment&apos;s beginning passed. Either way a contact has at most one activeenrollment in an automation, or one per value of its Enrollment key, by which the policy and thecooldown then count.
     * @return a {@link EntryPolicy}
     */
    @jakarta.annotation.Nullable
    public EntryPolicy getEntryPolicy() {
        return this.backingStore.get("entryPolicy");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("cooldownHours", (n) -> { this.setCooldownHours(n.getIntegerValue()); });
        deserializerMap.put("entryPolicy", (n) -> { this.setEntryPolicy(n.getEnumValue(EntryPolicy::forValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SegmentTriggerKind::forValue)); });
        deserializerMap.put("segment", (n) -> { this.setSegment(n.getObjectValue(SegmentRef::createFromDiscriminatorValue)); });
        deserializerMap.put("segmentVersion", (n) -> { this.setSegmentVersion(n.getObjectValue(VersionNumber::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link SegmentTriggerKind}
     */
    @jakarta.annotation.Nullable
    public SegmentTriggerKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the segment property value. The segment the trigger observes, by its live reference
     * @return a {@link SegmentRef}
     */
    @jakarta.annotation.Nullable
    public SegmentRef getSegment() {
        return this.backingStore.get("segment");
    }
    /**
     * Gets the segmentVersion property value. The number of the segment version the live version pinned at Publish, the one whose condition decides who enters; null in a draft, which follows the latest version. A newer version of the segment than this one is adopted by publishing the draft
     * @return a {@link VersionNumber}
     */
    @jakarta.annotation.Nullable
    public VersionNumber getSegmentVersion() {
        return this.backingStore.get("segmentVersion");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("cooldownHours", this.getCooldownHours());
        writer.writeEnumValue("entryPolicy", this.getEntryPolicy());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("segment", this.getSegment());
        writer.writeObjectValue("segmentVersion", this.getSegmentVersion());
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
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the cooldownHours property value. The least time, in whole hours, from the beginning of a contact&apos;s previous enrollment in anautomation to the beginning of the next, under the `again` entry policy: at least one hour
     * @param value Value to set for the cooldownHours property.
     */
    public void setCooldownHours(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("cooldownHours", value);
    }
    /**
     * Sets the entryPolicy property value. Whether an automation enrolls a contact again (ADR 0127): `once` enrolls a contact at most once,ever; `again` enrolls it again once its previous enrollment ended, however it ended, and thecooldown from that enrollment&apos;s beginning passed. Either way a contact has at most one activeenrollment in an automation, or one per value of its Enrollment key, by which the policy and thecooldown then count.
     * @param value Value to set for the entryPolicy property.
     */
    public void setEntryPolicy(@jakarta.annotation.Nullable final EntryPolicy value) {
        this.backingStore.set("entryPolicy", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final SegmentTriggerKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the segment property value. The segment the trigger observes, by its live reference
     * @param value Value to set for the segment property.
     */
    public void setSegment(@jakarta.annotation.Nullable final SegmentRef value) {
        this.backingStore.set("segment", value);
    }
    /**
     * Sets the segmentVersion property value. The number of the segment version the live version pinned at Publish, the one whose condition decides who enters; null in a draft, which follows the latest version. A newer version of the segment than this one is adopted by publishing the draft
     * @param value Value to set for the segmentVersion property.
     */
    public void setSegmentVersion(@jakarta.annotation.Nullable final VersionNumber value) {
        this.backingStore.set("segmentVersion", value);
    }
}
