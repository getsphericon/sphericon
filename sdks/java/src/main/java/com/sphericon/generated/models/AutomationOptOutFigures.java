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
import java.util.UUID;
/**
 * What one Record opt-out step did in the current period, over every version that had it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationOptOutFigures implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationOptOutFigures} and sets the default values.
     */
    public AutomationOptOutFigures() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationOptOutFigures}
     */
    @jakarta.annotation.Nonnull
    public static AutomationOptOutFigures createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationOptOutFigures();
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
     * Gets the done property value. Enrollments whose Contact the Step opted out, or found opted out already; one whose opt-out covered the Automation itself is counted here, as the Step completes and the Enrollment ends as exited
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getDone() {
        return this.backingStore.get("done");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("done", (n) -> { this.setDone(n.getIntegerValue()); });
        deserializerMap.put("skipped", (n) -> { this.setSkipped(n.getObjectValue(AutomationOptOutSkippedCounts::createFromDiscriminatorValue)); });
        deserializerMap.put("skippedTotal", (n) -> { this.setSkippedTotal(n.getIntegerValue()); });
        deserializerMap.put("stepId", (n) -> { this.setStepId(n.getUUIDValue()); });
        return deserializerMap;
    }
    /**
     * Gets the skipped property value. The skips by reason
     * @return a {@link AutomationOptOutSkippedCounts}
     */
    @jakarta.annotation.Nullable
    public AutomationOptOutSkippedCounts getSkipped() {
        return this.backingStore.get("skipped");
    }
    /**
     * Gets the skippedTotal property value. Enrollments the Step skipped, the sum of `skipped`
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSkippedTotal() {
        return this.backingStore.get("skippedTotal");
    }
    /**
     * Gets the stepId property value. The Record opt-out step&apos;s id, the same in every version
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getStepId() {
        return this.backingStore.get("stepId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("done", this.getDone());
        writer.writeObjectValue("skipped", this.getSkipped());
        writer.writeIntegerValue("skippedTotal", this.getSkippedTotal());
        writer.writeUUIDValue("stepId", this.getStepId());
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
     * Sets the done property value. Enrollments whose Contact the Step opted out, or found opted out already; one whose opt-out covered the Automation itself is counted here, as the Step completes and the Enrollment ends as exited
     * @param value Value to set for the done property.
     */
    public void setDone(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("done", value);
    }
    /**
     * Sets the skipped property value. The skips by reason
     * @param value Value to set for the skipped property.
     */
    public void setSkipped(@jakarta.annotation.Nullable final AutomationOptOutSkippedCounts value) {
        this.backingStore.set("skipped", value);
    }
    /**
     * Sets the skippedTotal property value. Enrollments the Step skipped, the sum of `skipped`
     * @param value Value to set for the skippedTotal property.
     */
    public void setSkippedTotal(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("skippedTotal", value);
    }
    /**
     * Sets the stepId property value. The Record opt-out step&apos;s id, the same in every version
     * @param value Value to set for the stepId property.
     */
    public void setStepId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("stepId", value);
    }
}
