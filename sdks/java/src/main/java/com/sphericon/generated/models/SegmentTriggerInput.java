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
 * Select a saved Segment. Saving the same Segment keeps the reviewed copy unless refreshed.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SegmentTriggerInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SegmentTriggerInput} and sets the default values.
     */
    public SegmentTriggerInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setCooldownHours(1);
        this.setEntryPolicy(EntryPolicy.forValue("once"));
        this.setRefresh(false);
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SegmentTriggerInput}
     */
    @jakarta.annotation.Nonnull
    public static SegmentTriggerInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SegmentTriggerInput();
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
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SegmentTriggerInputKind::forValue)); });
        deserializerMap.put("refresh", (n) -> { this.setRefresh(n.getBooleanValue()); });
        deserializerMap.put("segmentId", (n) -> { this.setSegmentId(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link SegmentTriggerInputKind}
     */
    @jakarta.annotation.Nullable
    public SegmentTriggerInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the refresh property value. Replace the reviewed audience with the Segment&apos;s current Condition and source metadata.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getRefresh() {
        return this.backingStore.get("refresh");
    }
    /**
     * Gets the segmentId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSegmentId() {
        return this.backingStore.get("segmentId");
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
        writer.writeBooleanValue("refresh", this.getRefresh());
        writer.writeStringValue("segmentId", this.getSegmentId());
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
    public void setKind(@jakarta.annotation.Nullable final SegmentTriggerInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the refresh property value. Replace the reviewed audience with the Segment&apos;s current Condition and source metadata.
     * @param value Value to set for the refresh property.
     */
    public void setRefresh(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("refresh", value);
    }
    /**
     * Sets the segmentId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the segmentId property.
     */
    public void setSegmentId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("segmentId", value);
    }
}
