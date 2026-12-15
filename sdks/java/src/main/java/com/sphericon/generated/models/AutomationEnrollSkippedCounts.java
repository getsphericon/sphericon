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
 * How many entries an Enroll step skipped, by reason. They are the entry checks&apos; reasons, in their order, `inactiveTarget`, the target being inactive or archived, and `dateTrigger`, the target&apos;s live version having a date Trigger: no check is made then, and nothing is recorded in the target.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationEnrollSkippedCounts implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationEnrollSkippedCounts} and sets the default values.
     */
    public AutomationEnrollSkippedCounts() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationEnrollSkippedCounts}
     */
    @jakarta.annotation.Nonnull
    public static AutomationEnrollSkippedCounts createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationEnrollSkippedCounts();
    }
    /**
     * Gets the activeEnrollment property value. The Contact had an active Enrollment in the target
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
     * Gets the cooldown property value. The Contact&apos;s previous Enrollment in the target began sooner than its cooldown
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCooldown() {
        return this.backingStore.get("cooldown");
    }
    /**
     * Gets the cycle property value. The enrolling Enrollment&apos;s chain already passed through the target
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCycle() {
        return this.backingStore.get("cycle");
    }
    /**
     * Gets the dateTrigger property value. The target&apos;s live version has a date Trigger, which only its occurrences enroll into, so no entry check was made
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getDateTrigger() {
        return this.backingStore.get("dateTrigger");
    }
    /**
     * Gets the enrollmentCeiling property value. The Contact had 10 active Enrollments in the keyed target, or 10 begun in a day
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
        deserializerMap.put("dateTrigger", (n) -> { this.setDateTrigger(n.getIntegerValue()); });
        deserializerMap.put("enrollmentCeiling", (n) -> { this.setEnrollmentCeiling(n.getIntegerValue()); });
        deserializerMap.put("inactiveTarget", (n) -> { this.setInactiveTarget(n.getIntegerValue()); });
        deserializerMap.put("noEnrollmentKey", (n) -> { this.setNoEnrollmentKey(n.getIntegerValue()); });
        deserializerMap.put("once", (n) -> { this.setOnce(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the inactiveTarget property value. The target was inactive or archived, so no entry check was made
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getInactiveTarget() {
        return this.backingStore.get("inactiveTarget");
    }
    /**
     * Gets the noEnrollmentKey property value. The entry was refused as no key: the Event copied lacks the property the target&apos;s Enrollment key names
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getNoEnrollmentKey() {
        return this.backingStore.get("noEnrollmentKey");
    }
    /**
     * Gets the once property value. The Contact had been enrolled in the target before, under its `once` Entry policy
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getOnce() {
        return this.backingStore.get("once");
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
        writer.writeIntegerValue("dateTrigger", this.getDateTrigger());
        writer.writeIntegerValue("enrollmentCeiling", this.getEnrollmentCeiling());
        writer.writeIntegerValue("inactiveTarget", this.getInactiveTarget());
        writer.writeIntegerValue("noEnrollmentKey", this.getNoEnrollmentKey());
        writer.writeIntegerValue("once", this.getOnce());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the activeEnrollment property value. The Contact had an active Enrollment in the target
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
     * Sets the cooldown property value. The Contact&apos;s previous Enrollment in the target began sooner than its cooldown
     * @param value Value to set for the cooldown property.
     */
    public void setCooldown(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("cooldown", value);
    }
    /**
     * Sets the cycle property value. The enrolling Enrollment&apos;s chain already passed through the target
     * @param value Value to set for the cycle property.
     */
    public void setCycle(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("cycle", value);
    }
    /**
     * Sets the dateTrigger property value. The target&apos;s live version has a date Trigger, which only its occurrences enroll into, so no entry check was made
     * @param value Value to set for the dateTrigger property.
     */
    public void setDateTrigger(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("dateTrigger", value);
    }
    /**
     * Sets the enrollmentCeiling property value. The Contact had 10 active Enrollments in the keyed target, or 10 begun in a day
     * @param value Value to set for the enrollmentCeiling property.
     */
    public void setEnrollmentCeiling(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("enrollmentCeiling", value);
    }
    /**
     * Sets the inactiveTarget property value. The target was inactive or archived, so no entry check was made
     * @param value Value to set for the inactiveTarget property.
     */
    public void setInactiveTarget(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("inactiveTarget", value);
    }
    /**
     * Sets the noEnrollmentKey property value. The entry was refused as no key: the Event copied lacks the property the target&apos;s Enrollment key names
     * @param value Value to set for the noEnrollmentKey property.
     */
    public void setNoEnrollmentKey(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("noEnrollmentKey", value);
    }
    /**
     * Sets the once property value. The Contact had been enrolled in the target before, under its `once` Entry policy
     * @param value Value to set for the once property.
     */
    public void setOnce(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("once", value);
    }
}
