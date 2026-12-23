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
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SyncRun implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SyncRun} and sets the default values.
     */
    public SyncRun() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SyncRun}
     */
    @jakarta.annotation.Nonnull
    public static SyncRun createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SyncRun();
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
     * Gets the counts property value. What the run has applied up to its last committed page.
     * @return a {@link StreamImportProgress}
     */
    @jakarta.annotation.Nullable
    public StreamImportProgress getCounts() {
        return this.backingStore.get("counts");
    }
    /**
     * Gets the error property value. The last failed read: of a failed run, or of a running one that waits to try again.
     * @return a {@link SyncRunError}
     */
    @jakarta.annotation.Nullable
    public SyncRunError getError() {
        return this.backingStore.get("error");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("counts", (n) -> { this.setCounts(n.getObjectValue(StreamImportProgress::createFromDiscriminatorValue)); });
        deserializerMap.put("error", (n) -> { this.setError(n.getObjectValue(SyncRunError::createFromDiscriminatorValue)); });
        deserializerMap.put("finishedAt", (n) -> { this.setFinishedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SyncRunKind::forValue)); });
        deserializerMap.put("lastSkipped", (n) -> { this.setLastSkipped(n.getObjectValue(SyncRunSkippedRecord::createFromDiscriminatorValue)); });
        deserializerMap.put("runState", (n) -> { this.setRunState(n.getEnumValue(SyncRunState::forValue)); });
        deserializerMap.put("startedAt", (n) -> { this.setStartedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the finishedAt property value. Left out while the run goes on.
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getFinishedAt() {
        return this.backingStore.get("finishedAt");
    }
    /**
     * Gets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the kind property value. What started a Sync run: a Member&apos;s import, or the schedule&apos;s reconciliation.
     * @return a {@link SyncRunKind}
     */
    @jakarta.annotation.Nullable
    public SyncRunKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the lastSkipped property value. The last record of the run the app refused. The run skipped it and went on.
     * @return a {@link SyncRunSkippedRecord}
     */
    @jakarta.annotation.Nullable
    public SyncRunSkippedRecord getLastSkipped() {
        return this.backingStore.get("lastSkipped");
    }
    /**
     * Gets the runState property value. Where a Sync run stands, or how it ended.
     * @return a {@link SyncRunState}
     */
    @jakarta.annotation.Nullable
    public SyncRunState getRunState() {
        return this.backingStore.get("runState");
    }
    /**
     * Gets the startedAt property value. The startedAt property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getStartedAt() {
        return this.backingStore.get("startedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("counts", this.getCounts());
        writer.writeObjectValue("error", this.getError());
        writer.writeOffsetDateTimeValue("finishedAt", this.getFinishedAt());
        writer.writeStringValue("id", this.getId());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("lastSkipped", this.getLastSkipped());
        writer.writeEnumValue("runState", this.getRunState());
        writer.writeOffsetDateTimeValue("startedAt", this.getStartedAt());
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
     * Sets the counts property value. What the run has applied up to its last committed page.
     * @param value Value to set for the counts property.
     */
    public void setCounts(@jakarta.annotation.Nullable final StreamImportProgress value) {
        this.backingStore.set("counts", value);
    }
    /**
     * Sets the error property value. The last failed read: of a failed run, or of a running one that waits to try again.
     * @param value Value to set for the error property.
     */
    public void setError(@jakarta.annotation.Nullable final SyncRunError value) {
        this.backingStore.set("error", value);
    }
    /**
     * Sets the finishedAt property value. Left out while the run goes on.
     * @param value Value to set for the finishedAt property.
     */
    public void setFinishedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("finishedAt", value);
    }
    /**
     * Sets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the kind property value. What started a Sync run: a Member&apos;s import, or the schedule&apos;s reconciliation.
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final SyncRunKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the lastSkipped property value. The last record of the run the app refused. The run skipped it and went on.
     * @param value Value to set for the lastSkipped property.
     */
    public void setLastSkipped(@jakarta.annotation.Nullable final SyncRunSkippedRecord value) {
        this.backingStore.set("lastSkipped", value);
    }
    /**
     * Sets the runState property value. Where a Sync run stands, or how it ended.
     * @param value Value to set for the runState property.
     */
    public void setRunState(@jakarta.annotation.Nullable final SyncRunState value) {
        this.backingStore.set("runState", value);
    }
    /**
     * Sets the startedAt property value. The startedAt property
     * @param value Value to set for the startedAt property.
     */
    public void setStartedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("startedAt", value);
    }
}
