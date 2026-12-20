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
import java.util.UUID;
/**
 * One Contact&apos;s progress through an Automation. Erased with the Contact.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EnrollmentResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EnrollmentResource} and sets the default values.
     */
    public EnrollmentResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EnrollmentResource}
     */
    @jakarta.annotation.Nonnull
    public static EnrollmentResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EnrollmentResource();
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
     * Gets the automationId property value. The Automation the Contact was enrolled in
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAutomationId() {
        return this.backingStore.get("automationId");
    }
    /**
     * Gets the awaited property value. The Events its Wait for event Steps arrived on, by name (ADR 0136): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
     * @return a {@link java.util.List<KeptEvent>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<KeptEvent> getAwaited() {
        return this.backingStore.get("awaited");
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
     * Gets the contactId property value. The enrolled Contact
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the createdAt property value. When the Contact was enrolled
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the currentStepId property value. Id of the Step of its version the Enrollment stands on (ADR 0122): a wait while it waits, the Step it ended on once it ended; absent only for a version of no Steps
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getCurrentStepId() {
        return this.backingStore.get("currentStepId");
    }
    /**
     * Gets the decidingAction property value. The Event action that decided the exit or goal, when one did.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDecidingAction() {
        return this.backingStore.get("decidingAction");
    }
    /**
     * Gets the deferralCause property value. Why the send of the Step the Enrollment stands on waits: the cause of its latest Deferral; absent whenever `deferredSince` is
     * @return a {@link DeferralCause}
     */
    @jakarta.annotation.Nullable
    public DeferralCause getDeferralCause() {
        return this.backingStore.get("deferralCause");
    }
    /**
     * Gets the deferredSince property value. Since when the send of the Step the Enrollment stands on waits: the first Deferral at the Step (ADR 0178); absent once it moves on, and while its send is not deferred
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getDeferredSince() {
        return this.backingStore.get("deferredSince");
    }
    /**
     * Gets the endedAt property value. When the Enrollment completed, failed, exited or reached its goal.
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getEndedAt() {
        return this.backingStore.get("endedAt");
    }
    /**
     * Gets the exitReason property value. Why an exited Enrollment stopped.
     * @return a {@link EnrollmentExitReason}
     */
    @jakarta.annotation.Nullable
    public EnrollmentExitReason getExitReason() {
        return this.backingStore.get("exitReason");
    }
    /**
     * Gets the failure property value. Present when the Enrollment failed.
     * @return a {@link EnrollmentFailure}
     */
    @jakarta.annotation.Nullable
    public EnrollmentFailure getFailure() {
        return this.backingStore.get("failure");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(21);
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getStringValue()); });
        deserializerMap.put("awaited", (n) -> { this.setAwaited(n.getCollectionOfObjectValues(KeptEvent::createFromDiscriminatorValue)); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getStringValue()); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("currentStepId", (n) -> { this.setCurrentStepId(n.getUUIDValue()); });
        deserializerMap.put("decidingAction", (n) -> { this.setDecidingAction(n.getStringValue()); });
        deserializerMap.put("deferralCause", (n) -> { this.setDeferralCause(n.getEnumValue(DeferralCause::forValue)); });
        deserializerMap.put("deferredSince", (n) -> { this.setDeferredSince(n.getOffsetDateTimeValue()); });
        deserializerMap.put("endedAt", (n) -> { this.setEndedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("exitReason", (n) -> { this.setExitReason(n.getEnumValue(EnrollmentExitReason::forValue)); });
        deserializerMap.put("failure", (n) -> { this.setFailure(n.getObjectValue(EnrollmentFailure::createFromDiscriminatorValue)); });
        deserializerMap.put("http", (n) -> { this.setHttp(n.getCollectionOfObjectValues(KeptResponse::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("keyValue", (n) -> { this.setKeyValue(n.getStringValue()); });
        deserializerMap.put("occurrence", (n) -> { this.setOccurrence(n.getObjectValue(EnrollmentOccurrence::createFromDiscriminatorValue)); });
        deserializerMap.put("ordinal", (n) -> { this.setOrdinal(n.getIntegerValue()); });
        deserializerMap.put("progressState", (n) -> { this.setProgressState(n.getEnumValue(EnrollmentProgressState::forValue)); });
        deserializerMap.put("resumeAt", (n) -> { this.setResumeAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("segmentEntry", (n) -> { this.setSegmentEntry(n.getObjectValue(SegmentEnrollmentEntry::createFromDiscriminatorValue)); });
        deserializerMap.put("timeline", (n) -> { this.setTimeline(n.getCollectionOfObjectValues(EnrollmentTimelineStep::createFromDiscriminatorValue)); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the http property value. The responses its HTTP steps received, by name (ADR 0161): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
     * @return a {@link java.util.List<KeptResponse>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<KeptResponse> getHttp() {
        return this.backingStore.get("http");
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
     * Gets the keyValue property value. The value of the automation&apos;s Enrollment key the triggering Event carried, the property&apos;sstring form (ADR 0165); absent for an automation with no key
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getKeyValue() {
        return this.backingStore.get("keyValue");
    }
    /**
     * Gets the occurrence property value. The occurrence of the automation&apos;s date Trigger the Enrollment was made for (ADR 0126): whichyear&apos;s anniversary, or the once date&apos;s one occurrence; absent for an Enrollment an Event or arule&apos;s enroll action began
     * @return a {@link EnrollmentOccurrence}
     */
    @jakarta.annotation.Nullable
    public EnrollmentOccurrence getOccurrence() {
        return this.backingStore.get("occurrence");
    }
    /**
     * Gets the ordinal property value. Which of the contact&apos;s enrollments in the automation it is: 1 for the first, plus one for eachafter it, an enrollment that ended as it was made included
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getOrdinal() {
        return this.backingStore.get("ordinal");
    }
    /**
     * Gets the progressState property value. Where the Enrollment is
     * @return a {@link EnrollmentProgressState}
     */
    @jakarta.annotation.Nullable
    public EnrollmentProgressState getProgressState() {
        return this.backingStore.get("progressState");
    }
    /**
     * Gets the resumeAt property value. When the wait the Enrollment stands on is due: a wait Step&apos;s, computed once when it reached the wait (ADR 0124), or, while the send of its Step is deferred, when the send is tried again (ADR 0178)
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getResumeAt() {
        return this.backingStore.get("resumeAt");
    }
    /**
     * Gets the segmentEntry property value. The Segment version and observation that started this Enrollment (ADR 0316).
     * @return a {@link SegmentEnrollmentEntry}
     */
    @jakarta.annotation.Nullable
    public SegmentEnrollmentEntry getSegmentEntry() {
        return this.backingStore.get("segmentEntry");
    }
    /**
     * Gets the timeline property value. The Steps the Enrollment reached, in order.
     * @return a {@link java.util.List<EnrollmentTimelineStep>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<EnrollmentTimelineStep> getTimeline() {
        return this.backingStore.get("timeline");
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
        writer.writeStringValue("automationId", this.getAutomationId());
        writer.writeCollectionOfObjectValues("awaited", this.getAwaited());
        writer.writeStringValue("contactId", this.getContactId());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeUUIDValue("currentStepId", this.getCurrentStepId());
        writer.writeStringValue("decidingAction", this.getDecidingAction());
        writer.writeEnumValue("deferralCause", this.getDeferralCause());
        writer.writeOffsetDateTimeValue("deferredSince", this.getDeferredSince());
        writer.writeOffsetDateTimeValue("endedAt", this.getEndedAt());
        writer.writeEnumValue("exitReason", this.getExitReason());
        writer.writeObjectValue("failure", this.getFailure());
        writer.writeCollectionOfObjectValues("http", this.getHttp());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("keyValue", this.getKeyValue());
        writer.writeObjectValue("occurrence", this.getOccurrence());
        writer.writeIntegerValue("ordinal", this.getOrdinal());
        writer.writeEnumValue("progressState", this.getProgressState());
        writer.writeOffsetDateTimeValue("resumeAt", this.getResumeAt());
        writer.writeObjectValue("segmentEntry", this.getSegmentEntry());
        writer.writeCollectionOfObjectValues("timeline", this.getTimeline());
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
     * Sets the automationId property value. The Automation the Contact was enrolled in
     * @param value Value to set for the automationId property.
     */
    public void setAutomationId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("automationId", value);
    }
    /**
     * Sets the awaited property value. The Events its Wait for event Steps arrived on, by name (ADR 0136): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
     * @param value Value to set for the awaited property.
     */
    public void setAwaited(@jakarta.annotation.Nullable final java.util.List<KeptEvent> value) {
        this.backingStore.set("awaited", value);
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
     * Sets the contactId property value. The enrolled Contact
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the createdAt property value. When the Contact was enrolled
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the currentStepId property value. Id of the Step of its version the Enrollment stands on (ADR 0122): a wait while it waits, the Step it ended on once it ended; absent only for a version of no Steps
     * @param value Value to set for the currentStepId property.
     */
    public void setCurrentStepId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("currentStepId", value);
    }
    /**
     * Sets the decidingAction property value. The Event action that decided the exit or goal, when one did.
     * @param value Value to set for the decidingAction property.
     */
    public void setDecidingAction(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("decidingAction", value);
    }
    /**
     * Sets the deferralCause property value. Why the send of the Step the Enrollment stands on waits: the cause of its latest Deferral; absent whenever `deferredSince` is
     * @param value Value to set for the deferralCause property.
     */
    public void setDeferralCause(@jakarta.annotation.Nullable final DeferralCause value) {
        this.backingStore.set("deferralCause", value);
    }
    /**
     * Sets the deferredSince property value. Since when the send of the Step the Enrollment stands on waits: the first Deferral at the Step (ADR 0178); absent once it moves on, and while its send is not deferred
     * @param value Value to set for the deferredSince property.
     */
    public void setDeferredSince(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("deferredSince", value);
    }
    /**
     * Sets the endedAt property value. When the Enrollment completed, failed, exited or reached its goal.
     * @param value Value to set for the endedAt property.
     */
    public void setEndedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("endedAt", value);
    }
    /**
     * Sets the exitReason property value. Why an exited Enrollment stopped.
     * @param value Value to set for the exitReason property.
     */
    public void setExitReason(@jakarta.annotation.Nullable final EnrollmentExitReason value) {
        this.backingStore.set("exitReason", value);
    }
    /**
     * Sets the failure property value. Present when the Enrollment failed.
     * @param value Value to set for the failure property.
     */
    public void setFailure(@jakarta.annotation.Nullable final EnrollmentFailure value) {
        this.backingStore.set("failure", value);
    }
    /**
     * Sets the http property value. The responses its HTTP steps received, by name (ADR 0161): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
     * @param value Value to set for the http property.
     */
    public void setHttp(@jakarta.annotation.Nullable final java.util.List<KeptResponse> value) {
        this.backingStore.set("http", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the keyValue property value. The value of the automation&apos;s Enrollment key the triggering Event carried, the property&apos;sstring form (ADR 0165); absent for an automation with no key
     * @param value Value to set for the keyValue property.
     */
    public void setKeyValue(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("keyValue", value);
    }
    /**
     * Sets the occurrence property value. The occurrence of the automation&apos;s date Trigger the Enrollment was made for (ADR 0126): whichyear&apos;s anniversary, or the once date&apos;s one occurrence; absent for an Enrollment an Event or arule&apos;s enroll action began
     * @param value Value to set for the occurrence property.
     */
    public void setOccurrence(@jakarta.annotation.Nullable final EnrollmentOccurrence value) {
        this.backingStore.set("occurrence", value);
    }
    /**
     * Sets the ordinal property value. Which of the contact&apos;s enrollments in the automation it is: 1 for the first, plus one for eachafter it, an enrollment that ended as it was made included
     * @param value Value to set for the ordinal property.
     */
    public void setOrdinal(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("ordinal", value);
    }
    /**
     * Sets the progressState property value. Where the Enrollment is
     * @param value Value to set for the progressState property.
     */
    public void setProgressState(@jakarta.annotation.Nullable final EnrollmentProgressState value) {
        this.backingStore.set("progressState", value);
    }
    /**
     * Sets the resumeAt property value. When the wait the Enrollment stands on is due: a wait Step&apos;s, computed once when it reached the wait (ADR 0124), or, while the send of its Step is deferred, when the send is tried again (ADR 0178)
     * @param value Value to set for the resumeAt property.
     */
    public void setResumeAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("resumeAt", value);
    }
    /**
     * Sets the segmentEntry property value. The Segment version and observation that started this Enrollment (ADR 0316).
     * @param value Value to set for the segmentEntry property.
     */
    public void setSegmentEntry(@jakarta.annotation.Nullable final SegmentEnrollmentEntry value) {
        this.backingStore.set("segmentEntry", value);
    }
    /**
     * Sets the timeline property value. The Steps the Enrollment reached, in order.
     * @param value Value to set for the timeline property.
     */
    public void setTimeline(@jakarta.annotation.Nullable final java.util.List<EnrollmentTimelineStep> value) {
        this.backingStore.set("timeline", value);
    }
    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
}
