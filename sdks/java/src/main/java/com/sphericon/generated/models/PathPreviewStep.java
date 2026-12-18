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
 * One Step on the previewed path.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PathPreviewStep implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link PathPreviewStep} and sets the default values.
     */
    public PathPreviewStep() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link PathPreviewStep}
     */
    @jakarta.annotation.Nonnull
    public static PathPreviewStep createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new PathPreviewStep();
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
     * Gets the branchOutcomes property value. The branchOutcomes property
     * @return a {@link PathPreviewStepBranchOutcomes}
     */
    @jakarta.annotation.Nullable
    public PathPreviewStepBranchOutcomes getBranchOutcomes() {
        return this.backingStore.get("branchOutcomes");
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
     * Gets the effectReason property value. Why an Enroll, Set field or Notify step would be skipped.
     * @return a {@link StepSkipReason}
     */
    @jakarta.annotation.Nullable
    public StepSkipReason getEffectReason() {
        return this.backingStore.get("effectReason");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(16);
        deserializerMap.put("branchOutcomes", (n) -> { this.setBranchOutcomes(n.getObjectValue(PathPreviewStepBranchOutcomes::createFromDiscriminatorValue)); });
        deserializerMap.put("dueAt", (n) -> { this.setDueAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("effectReason", (n) -> { this.setEffectReason(n.getEnumValue(StepSkipReason::forValue)); });
        deserializerMap.put("entryVerdict", (n) -> { this.setEntryVerdict(n.getEnumValue(EntryVerdict::forValue)); });
        deserializerMap.put("field", (n) -> { this.setField(n.getStringValue()); });
        deserializerMap.put("fieldValue", (n) -> { this.setFieldValue(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("httpHost", (n) -> { this.setHttpHost(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AutomationStepKind::forValue)); });
        deserializerMap.put("notification", (n) -> { this.setNotification(n.getStringValue()); });
        deserializerMap.put("pathId", (n) -> { this.setPathId(n.getUUIDValue()); });
        deserializerMap.put("reachedAt", (n) -> { this.setReachedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("recipientIds", (n) -> { this.setRecipientIds(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("send", (n) -> { this.setSend(n.getObjectValue(PathPreviewSend::createFromDiscriminatorValue)); });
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
     * Gets the httpHost property value. The httpHost property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getHttpHost() {
        return this.backingStore.get("httpHost");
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
     * Gets the notification property value. The notification property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getNotification() {
        return this.backingStore.get("notification");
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
     * Gets the send property value. The message and sending verdict a send Step would have.
     * @return a {@link PathPreviewSend}
     */
    @jakarta.annotation.Nullable
    public PathPreviewSend getSend() {
        return this.backingStore.get("send");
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
     * Gets the wentOn property value. Why a Wait until went on at once: its moment has passed (`past`), the Contact holds no date in thefield (`no_date`), or the moment lies more than 366 days ahead (`beyond_bound`).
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
        writer.writeOffsetDateTimeValue("dueAt", this.getDueAt());
        writer.writeEnumValue("effectReason", this.getEffectReason());
        writer.writeEnumValue("entryVerdict", this.getEntryVerdict());
        writer.writeStringValue("field", this.getField());
        writer.writeObjectValue("fieldValue", this.getFieldValue());
        writer.writeStringValue("httpHost", this.getHttpHost());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("notification", this.getNotification());
        writer.writeUUIDValue("pathId", this.getPathId());
        writer.writeOffsetDateTimeValue("reachedAt", this.getReachedAt());
        writer.writeCollectionOfPrimitiveValues("recipientIds", this.getRecipientIds());
        writer.writeObjectValue("send", this.getSend());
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
     * Sets the branchOutcomes property value. The branchOutcomes property
     * @param value Value to set for the branchOutcomes property.
     */
    public void setBranchOutcomes(@jakarta.annotation.Nullable final PathPreviewStepBranchOutcomes value) {
        this.backingStore.set("branchOutcomes", value);
    }
    /**
     * Sets the dueAt property value. The dueAt property
     * @param value Value to set for the dueAt property.
     */
    public void setDueAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("dueAt", value);
    }
    /**
     * Sets the effectReason property value. Why an Enroll, Set field or Notify step would be skipped.
     * @param value Value to set for the effectReason property.
     */
    public void setEffectReason(@jakarta.annotation.Nullable final StepSkipReason value) {
        this.backingStore.set("effectReason", value);
    }
    /**
     * Sets the entryVerdict property value. What an Enroll step did with the entry into its target: enrolled the Contact, or skipped the entry(the step&apos;s skip reason says why).
     * @param value Value to set for the entryVerdict property.
     */
    public void setEntryVerdict(@jakarta.annotation.Nullable final EntryVerdict value) {
        this.backingStore.set("entryVerdict", value);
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
     * Sets the httpHost property value. The httpHost property
     * @param value Value to set for the httpHost property.
     */
    public void setHttpHost(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("httpHost", value);
    }
    /**
     * Sets the kind property value. A Step&apos;s kind: its `type` in the automation.
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final AutomationStepKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the notification property value. The notification property
     * @param value Value to set for the notification property.
     */
    public void setNotification(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("notification", value);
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
     * Sets the send property value. The message and sending verdict a send Step would have.
     * @param value Value to set for the send property.
     */
    public void setSend(@jakarta.annotation.Nullable final PathPreviewSend value) {
        this.backingStore.set("send", value);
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
     * Sets the wentOn property value. Why a Wait until went on at once: its moment has passed (`past`), the Contact holds no date in thefield (`no_date`), or the moment lies more than 366 days ahead (`beyond_bound`).
     * @param value Value to set for the wentOn property.
     */
    public void setWentOn(@jakarta.annotation.Nullable final WaitUntilWentOn value) {
        this.backingStore.set("wentOn", value);
    }
}
