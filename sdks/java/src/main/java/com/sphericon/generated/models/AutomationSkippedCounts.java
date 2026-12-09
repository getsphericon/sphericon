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
 * How many entries into an automation were skipped, by reason
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationSkippedCounts implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationSkippedCounts} and sets the default values.
     */
    public AutomationSkippedCounts() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationSkippedCounts}
     */
    @jakarta.annotation.Nonnull
    public static AutomationSkippedCounts createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationSkippedCounts();
    }
    /**
     * Gets the activeEnrollment property value. Entries whose Event occurred while an enrollment of the contact was active
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getActiveEnrollment() {
        return this.backingStore.get("activeEnrollment");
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
     * Gets the cooldown property value. Entries sooner after the beginning of the contact&apos;s previous enrollment than the cooldown
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCooldown() {
        return this.backingStore.get("cooldown");
    }
    /**
     * Gets the cycle property value. Entries caused by a chain of events that already passed through the automation
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCycle() {
        return this.backingStore.get("cycle");
    }
    /**
     * Gets the enrollmentCeiling property value. Entries of a contact that had 10 active enrollments in the keyed automation, or 10 begun in aday
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getEnrollmentCeiling() {
        return this.backingStore.get("enrollmentCeiling");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("activeEnrollment", (n) -> { this.setActiveEnrollment(n.getIntegerValue()); });
        deserializerMap.put("cooldown", (n) -> { this.setCooldown(n.getIntegerValue()); });
        deserializerMap.put("cycle", (n) -> { this.setCycle(n.getIntegerValue()); });
        deserializerMap.put("enrollmentCeiling", (n) -> { this.setEnrollmentCeiling(n.getIntegerValue()); });
        deserializerMap.put("missed", (n) -> { this.setMissed(n.getIntegerValue()); });
        deserializerMap.put("noEnrollmentKey", (n) -> { this.setNoEnrollmentKey(n.getIntegerValue()); });
        deserializerMap.put("once", (n) -> { this.setOnce(n.getIntegerValue()); });
        deserializerMap.put("sendLocked", (n) -> { this.setSendLocked(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the missed property value. Occurrences of a date Trigger (ADR 0126) the scheduler reached 24 hours late or more whiletheir date was already set at their moment, which enroll no one; a date set after itsoccurrence counts nothing
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getMissed() {
        return this.backingStore.get("missed");
    }
    /**
     * Gets the noEnrollmentKey property value. Entries whose Event lacked the property the automation&apos;s Enrollment key names
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getNoEnrollmentKey() {
        return this.backingStore.get("noEnrollmentKey");
    }
    /**
     * Gets the once property value. Entries of a contact enrolled in the automation before, which enrolls a contact once
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getOnce() {
        return this.backingStore.get("once");
    }
    /**
     * Gets the sendLocked property value. Occurrences of a date Trigger whose date was set through an Agent connection without mcp:send, whichenroll no one while it stays so; a later write of another value without the mark may still enroll the sameoccurrence within 24 hours, which then counts as entered too
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSendLocked() {
        return this.backingStore.get("sendLocked");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("activeEnrollment", this.getActiveEnrollment());
        writer.writeIntegerValue("cooldown", this.getCooldown());
        writer.writeIntegerValue("cycle", this.getCycle());
        writer.writeIntegerValue("enrollmentCeiling", this.getEnrollmentCeiling());
        writer.writeIntegerValue("missed", this.getMissed());
        writer.writeIntegerValue("noEnrollmentKey", this.getNoEnrollmentKey());
        writer.writeIntegerValue("once", this.getOnce());
        writer.writeIntegerValue("sendLocked", this.getSendLocked());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the activeEnrollment property value. Entries whose Event occurred while an enrollment of the contact was active
     * @param value Value to set for the activeEnrollment property.
     */
    public void setActiveEnrollment(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("activeEnrollment", value);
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
     * Sets the cooldown property value. Entries sooner after the beginning of the contact&apos;s previous enrollment than the cooldown
     * @param value Value to set for the cooldown property.
     */
    public void setCooldown(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("cooldown", value);
    }
    /**
     * Sets the cycle property value. Entries caused by a chain of events that already passed through the automation
     * @param value Value to set for the cycle property.
     */
    public void setCycle(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("cycle", value);
    }
    /**
     * Sets the enrollmentCeiling property value. Entries of a contact that had 10 active enrollments in the keyed automation, or 10 begun in aday
     * @param value Value to set for the enrollmentCeiling property.
     */
    public void setEnrollmentCeiling(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("enrollmentCeiling", value);
    }
    /**
     * Sets the missed property value. Occurrences of a date Trigger (ADR 0126) the scheduler reached 24 hours late or more whiletheir date was already set at their moment, which enroll no one; a date set after itsoccurrence counts nothing
     * @param value Value to set for the missed property.
     */
    public void setMissed(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("missed", value);
    }
    /**
     * Sets the noEnrollmentKey property value. Entries whose Event lacked the property the automation&apos;s Enrollment key names
     * @param value Value to set for the noEnrollmentKey property.
     */
    public void setNoEnrollmentKey(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("noEnrollmentKey", value);
    }
    /**
     * Sets the once property value. Entries of a contact enrolled in the automation before, which enrolls a contact once
     * @param value Value to set for the once property.
     */
    public void setOnce(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("once", value);
    }
    /**
     * Sets the sendLocked property value. Occurrences of a date Trigger whose date was set through an Agent connection without mcp:send, whichenroll no one while it stays so; a later write of another value without the mark may still enroll the sameoccurrence within 24 hours, which then counts as entered too
     * @param value Value to set for the sendLocked property.
     */
    public void setSendLocked(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("sendLocked", value);
    }
}
