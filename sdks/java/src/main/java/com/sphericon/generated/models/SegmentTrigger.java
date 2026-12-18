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
 * A reviewed copy of a saved Segment (ADR 0303).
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
     * Gets the condition property value. A Segment&apos;s Condition: the tree of tests a Contact matches
     * @return a {@link SegmentCondition}
     */
    @jakarta.annotation.Nullable
    public SegmentCondition getCondition() {
        return this.backingStore.get("condition");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("condition", (n) -> { this.setCondition(n.getObjectValue(SegmentCondition::createFromDiscriminatorValue)); });
        deserializerMap.put("cooldownHours", (n) -> { this.setCooldownHours(n.getIntegerValue()); });
        deserializerMap.put("entryPolicy", (n) -> { this.setEntryPolicy(n.getEnumValue(EntryPolicy::forValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SegmentTriggerKind::forValue)); });
        deserializerMap.put("segmentId", (n) -> { this.setSegmentId(n.getStringValue()); });
        deserializerMap.put("segmentName", (n) -> { this.setSegmentName(n.getStringValue()); });
        deserializerMap.put("segmentRevision", (n) -> { this.setSegmentRevision(n.getIntegerValue()); });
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
     * Gets the segmentId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSegmentId() {
        return this.backingStore.get("segmentId");
    }
    /**
     * Gets the segmentName property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSegmentName() {
        return this.backingStore.get("segmentName");
    }
    /**
     * Gets the segmentRevision property value. The revision of a resource a person edits (ADR 0119), starting at 1: every write of what itshows moves it, a background job&apos;s record of its own (a delivery failure, a provider&apos;s reading)does not.The resource carries the one of the state it shows, and an update names the one it was made on:a stale one is a 409 with code `revision_changed`, and nothing is written.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSegmentRevision() {
        return this.backingStore.get("segmentRevision");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("condition", this.getCondition());
        writer.writeIntegerValue("cooldownHours", this.getCooldownHours());
        writer.writeEnumValue("entryPolicy", this.getEntryPolicy());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("segmentId", this.getSegmentId());
        writer.writeStringValue("segmentName", this.getSegmentName());
        writer.writeIntegerValue("segmentRevision", this.getSegmentRevision());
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
     * Sets the condition property value. A Segment&apos;s Condition: the tree of tests a Contact matches
     * @param value Value to set for the condition property.
     */
    public void setCondition(@jakarta.annotation.Nullable final SegmentCondition value) {
        this.backingStore.set("condition", value);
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
     * Sets the segmentId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the segmentId property.
     */
    public void setSegmentId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("segmentId", value);
    }
    /**
     * Sets the segmentName property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @param value Value to set for the segmentName property.
     */
    public void setSegmentName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("segmentName", value);
    }
    /**
     * Sets the segmentRevision property value. The revision of a resource a person edits (ADR 0119), starting at 1: every write of what itshows moves it, a background job&apos;s record of its own (a delivery failure, a provider&apos;s reading)does not.The resource carries the one of the state it shows, and an update names the one it was made on:a stale one is a 409 with code `revision_changed`, and nothing is written.
     * @param value Value to set for the segmentRevision property.
     */
    public void setSegmentRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("segmentRevision", value);
    }
}
