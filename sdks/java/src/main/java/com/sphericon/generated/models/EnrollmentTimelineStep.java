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
 * A Step the Enrollment reached, in the order it reached it.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EnrollmentTimelineStep implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EnrollmentTimelineStep} and sets the default values.
     */
    public EnrollmentTimelineStep() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EnrollmentTimelineStep}
     */
    @jakarta.annotation.Nonnull
    public static EnrollmentTimelineStep createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EnrollmentTimelineStep();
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
     * Gets the branchOutcomes property value. The truth of each Branch Condition, keyed by path ID.
     * @return a {@link EnrollmentTimelineStepBranchOutcomes}
     */
    @jakarta.annotation.Nullable
    public EnrollmentTimelineStepBranchOutcomes getBranchOutcomes() {
        return this.backingStore.get("branchOutcomes");
    }
    /**
     * Gets the deferralCause property value. What a Deferral waits for: the send is not consumed and goes through every check again when it is retried
     * @return a {@link DeferralCause}
     */
    @jakarta.annotation.Nullable
    public DeferralCause getDeferralCause() {
        return this.backingStore.get("deferralCause");
    }
    /**
     * Gets the deferredSince property value. The deferredSince property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getDeferredSince() {
        return this.backingStore.get("deferredSince");
    }
    /**
     * Gets the dueAt property value. The dueAt property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getDueAt() {
        return this.backingStore.get("dueAt");
    }
    /**
     * Gets the entryVerdict property value. What an Enroll step did with the entry into its target: enrolled the Contact, or skipped the entry(the step&apos;s skip reason says why).
     * @return a {@link EntryVerdict}
     */
    @jakarta.annotation.Nullable
    public EntryVerdict getEntryVerdict() {
        return this.backingStore.get("entryVerdict");
    }
    /**
     * Gets the failure property value. Why the Step&apos;s message failed, in the provider&apos;s or the renderer&apos;s words.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFailure() {
        return this.backingStore.get("failure");
    }
    /**
     * Gets the field property value. The field property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getField() {
        return this.backingStore.get("field");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(23);
        deserializerMap.put("branchOutcomes", (n) -> { this.setBranchOutcomes(n.getObjectValue(EnrollmentTimelineStepBranchOutcomes::createFromDiscriminatorValue)); });
        deserializerMap.put("deferralCause", (n) -> { this.setDeferralCause(n.getEnumValue(DeferralCause::forValue)); });
        deserializerMap.put("deferredSince", (n) -> { this.setDeferredSince(n.getOffsetDateTimeValue()); });
        deserializerMap.put("dueAt", (n) -> { this.setDueAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("entryVerdict", (n) -> { this.setEntryVerdict(n.getEnumValue(EntryVerdict::forValue)); });
        deserializerMap.put("failure", (n) -> { this.setFailure(n.getStringValue()); });
        deserializerMap.put("field", (n) -> { this.setField(n.getStringValue()); });
        deserializerMap.put("fieldValue", (n) -> { this.setFieldValue(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("httpFailure", (n) -> { this.setHttpFailure(n.getEnumValue(EnrollmentFailureKind::forValue)); });
        deserializerMap.put("httpStatus", (n) -> { this.setHttpStatus(n.getIntegerValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AutomationStepKind::forValue)); });
        deserializerMap.put("leftAt", (n) -> { this.setLeftAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("messageState", (n) -> { this.setMessageState(n.getEnumValue(StepMessageState::forValue)); });
        deserializerMap.put("notification", (n) -> { this.setNotification(n.getStringValue()); });
        deserializerMap.put("outcome", (n) -> { this.setOutcome(n.getEnumValue(StepOutcome::forValue)); });
        deserializerMap.put("pathId", (n) -> { this.setPathId(n.getUUIDValue()); });
        deserializerMap.put("reachedAt", (n) -> { this.setReachedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("recipientIds", (n) -> { this.setRecipientIds(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("retryAt", (n) -> { this.setRetryAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("skipReason", (n) -> { this.setSkipReason(n.getEnumValue(StepSkipReason::forValue)); });
        deserializerMap.put("stepId", (n) -> { this.setStepId(n.getUUIDValue()); });
        deserializerMap.put("targetAutomationId", (n) -> { this.setTargetAutomationId(n.getStringValue()); });
        deserializerMap.put("wentOn", (n) -> { this.setWentOn(n.getEnumValue(WaitUntilWentOn::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the fieldValue property value. A JSON object whose members the contract leaves open: custom field values, event properties,integration params, an audit diff. One named model, so every surface&apos;s Go code has one type forit rather than one per field.
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getFieldValue() {
        return this.backingStore.get("fieldValue");
    }
    /**
     * Gets the httpFailure property value. Why an HTTP step failed the Enrollment.
     * @return a {@link EnrollmentFailureKind}
     */
    @jakarta.annotation.Nullable
    public EnrollmentFailureKind getHttpFailure() {
        return this.backingStore.get("httpFailure");
    }
    /**
     * Gets the httpStatus property value. The httpStatus property
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getHttpStatus() {
        return this.backingStore.get("httpStatus");
    }
    /**
     * Gets the kind property value. A Step&apos;s kind: its `type` in the automation.
     * @return a {@link AutomationStepKind}
     */
    @jakarta.annotation.Nullable
    public AutomationStepKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the leftAt property value. The leftAt property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getLeftAt() {
        return this.backingStore.get("leftAt");
    }
    /**
     * Gets the messageState property value. Where a send Step&apos;s message is.
     * @return a {@link StepMessageState}
     */
    @jakarta.annotation.Nullable
    public StepMessageState getMessageState() {
        return this.backingStore.get("messageState");
    }
    /**
     * Gets the notification property value. The notification property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getNotification() {
        return this.backingStore.get("notification");
    }
    /**
     * Gets the outcome property value. How the Enrollment left the Step; absent while it stands on it.
     * @return a {@link StepOutcome}
     */
    @jakarta.annotation.Nullable
    public StepOutcome getOutcome() {
        return this.backingStore.get("outcome");
    }
    /**
     * Gets the pathId property value. The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getPathId() {
        return this.backingStore.get("pathId");
    }
    /**
     * Gets the reachedAt property value. The reachedAt property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getReachedAt() {
        return this.backingStore.get("reachedAt");
    }
    /**
     * Gets the recipientIds property value. The recipientIds property
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getRecipientIds() {
        return this.backingStore.get("recipientIds");
    }
    /**
     * Gets the retryAt property value. The retryAt property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getRetryAt() {
        return this.backingStore.get("retryAt");
    }
    /**
     * Gets the skipReason property value. Why the Step, or its message, was skipped.
     * @return a {@link StepSkipReason}
     */
    @jakarta.annotation.Nullable
    public StepSkipReason getSkipReason() {
        return this.backingStore.get("skipReason");
    }
    /**
     * Gets the stepId property value. The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getStepId() {
        return this.backingStore.get("stepId");
    }
    /**
     * Gets the targetAutomationId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTargetAutomationId() {
        return this.backingStore.get("targetAutomationId");
    }
    /**
     * Gets the wentOn property value. Why a Wait until advanced immediately.
     * @return a {@link WaitUntilWentOn}
     */
    @jakarta.annotation.Nullable
    public WaitUntilWentOn getWentOn() {
        return this.backingStore.get("wentOn");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("branchOutcomes", this.getBranchOutcomes());
        writer.writeEnumValue("deferralCause", this.getDeferralCause());
        writer.writeOffsetDateTimeValue("deferredSince", this.getDeferredSince());
        writer.writeOffsetDateTimeValue("dueAt", this.getDueAt());
        writer.writeEnumValue("entryVerdict", this.getEntryVerdict());
        writer.writeStringValue("failure", this.getFailure());
        writer.writeStringValue("field", this.getField());
        writer.writeObjectValue("fieldValue", this.getFieldValue());
        writer.writeEnumValue("httpFailure", this.getHttpFailure());
        writer.writeIntegerValue("httpStatus", this.getHttpStatus());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeOffsetDateTimeValue("leftAt", this.getLeftAt());
        writer.writeEnumValue("messageState", this.getMessageState());
        writer.writeStringValue("notification", this.getNotification());
        writer.writeEnumValue("outcome", this.getOutcome());
        writer.writeUUIDValue("pathId", this.getPathId());
        writer.writeOffsetDateTimeValue("reachedAt", this.getReachedAt());
        writer.writeCollectionOfPrimitiveValues("recipientIds", this.getRecipientIds());
        writer.writeOffsetDateTimeValue("retryAt", this.getRetryAt());
        writer.writeEnumValue("skipReason", this.getSkipReason());
        writer.writeUUIDValue("stepId", this.getStepId());
        writer.writeStringValue("targetAutomationId", this.getTargetAutomationId());
        writer.writeEnumValue("wentOn", this.getWentOn());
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
     * Sets the branchOutcomes property value. The truth of each Branch Condition, keyed by path ID.
     * @param value Value to set for the branchOutcomes property.
     */
    public void setBranchOutcomes(@jakarta.annotation.Nullable final EnrollmentTimelineStepBranchOutcomes value) {
        this.backingStore.set("branchOutcomes", value);
    }
    /**
     * Sets the deferralCause property value. What a Deferral waits for: the send is not consumed and goes through every check again when it is retried
     * @param value Value to set for the deferralCause property.
     */
    public void setDeferralCause(@jakarta.annotation.Nullable final DeferralCause value) {
        this.backingStore.set("deferralCause", value);
    }
    /**
     * Sets the deferredSince property value. The deferredSince property
     * @param value Value to set for the deferredSince property.
     */
    public void setDeferredSince(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("deferredSince", value);
    }
    /**
     * Sets the dueAt property value. The dueAt property
     * @param value Value to set for the dueAt property.
     */
    public void setDueAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("dueAt", value);
    }
    /**
     * Sets the entryVerdict property value. What an Enroll step did with the entry into its target: enrolled the Contact, or skipped the entry(the step&apos;s skip reason says why).
     * @param value Value to set for the entryVerdict property.
     */
    public void setEntryVerdict(@jakarta.annotation.Nullable final EntryVerdict value) {
        this.backingStore.set("entryVerdict", value);
    }
    /**
     * Sets the failure property value. Why the Step&apos;s message failed, in the provider&apos;s or the renderer&apos;s words.
     * @param value Value to set for the failure property.
     */
    public void setFailure(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("failure", value);
    }
    /**
     * Sets the field property value. The field property
     * @param value Value to set for the field property.
     */
    public void setField(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("field", value);
    }
    /**
     * Sets the fieldValue property value. A JSON object whose members the contract leaves open: custom field values, event properties,integration params, an audit diff. One named model, so every surface&apos;s Go code has one type forit rather than one per field.
     * @param value Value to set for the fieldValue property.
     */
    public void setFieldValue(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("fieldValue", value);
    }
    /**
     * Sets the httpFailure property value. Why an HTTP step failed the Enrollment.
     * @param value Value to set for the httpFailure property.
     */
    public void setHttpFailure(@jakarta.annotation.Nullable final EnrollmentFailureKind value) {
        this.backingStore.set("httpFailure", value);
    }
    /**
     * Sets the httpStatus property value. The httpStatus property
     * @param value Value to set for the httpStatus property.
     */
    public void setHttpStatus(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("httpStatus", value);
    }
    /**
     * Sets the kind property value. A Step&apos;s kind: its `type` in the automation.
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final AutomationStepKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the leftAt property value. The leftAt property
     * @param value Value to set for the leftAt property.
     */
    public void setLeftAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("leftAt", value);
    }
    /**
     * Sets the messageState property value. Where a send Step&apos;s message is.
     * @param value Value to set for the messageState property.
     */
    public void setMessageState(@jakarta.annotation.Nullable final StepMessageState value) {
        this.backingStore.set("messageState", value);
    }
    /**
     * Sets the notification property value. The notification property
     * @param value Value to set for the notification property.
     */
    public void setNotification(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("notification", value);
    }
    /**
     * Sets the outcome property value. How the Enrollment left the Step; absent while it stands on it.
     * @param value Value to set for the outcome property.
     */
    public void setOutcome(@jakarta.annotation.Nullable final StepOutcome value) {
        this.backingStore.set("outcome", value);
    }
    /**
     * Sets the pathId property value. The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
     * @param value Value to set for the pathId property.
     */
    public void setPathId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("pathId", value);
    }
    /**
     * Sets the reachedAt property value. The reachedAt property
     * @param value Value to set for the reachedAt property.
     */
    public void setReachedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("reachedAt", value);
    }
    /**
     * Sets the recipientIds property value. The recipientIds property
     * @param value Value to set for the recipientIds property.
     */
    public void setRecipientIds(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("recipientIds", value);
    }
    /**
     * Sets the retryAt property value. The retryAt property
     * @param value Value to set for the retryAt property.
     */
    public void setRetryAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("retryAt", value);
    }
    /**
     * Sets the skipReason property value. Why the Step, or its message, was skipped.
     * @param value Value to set for the skipReason property.
     */
    public void setSkipReason(@jakarta.annotation.Nullable final StepSkipReason value) {
        this.backingStore.set("skipReason", value);
    }
    /**
     * Sets the stepId property value. The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
     * @param value Value to set for the stepId property.
     */
    public void setStepId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("stepId", value);
    }
    /**
     * Sets the targetAutomationId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the targetAutomationId property.
     */
    public void setTargetAutomationId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("targetAutomationId", value);
    }
    /**
     * Sets the wentOn property value. Why a Wait until advanced immediately.
     * @param value Value to set for the wentOn property.
     */
    public void setWentOn(@jakarta.annotation.Nullable final WaitUntilWentOn value) {
        this.backingStore.set("wentOn", value);
    }
}
