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
 * One step of an automation&apos;s results: a Report day, or in a period longer than 92 days a week fromMonday, of which the first and the last may be cut by the period
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationResultsPoint implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationResultsPoint} and sets the default values.
     */
    public AutomationResultsPoint() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationResultsPoint}
     */
    @jakarta.annotation.Nonnull
    public static AutomationResultsPoint createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationResultsPoint();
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
     * Gets the completed property value. Enrollments that walked every step and ended in it
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCompleted() {
        return this.backingStore.get("completed");
    }
    /**
     * Gets the entered property value. Enrollments that began: their triggering Event occurred in it
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getEntered() {
        return this.backingStore.get("entered");
    }
    /**
     * Gets the exited property value. Enrollments that left early in it, for example after a matching exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getExited() {
        return this.backingStore.get("exited");
    }
    /**
     * Gets the failed property value. Enrollments that ended in it on a step that failed
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getFailed() {
        return this.backingStore.get("failed");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("completed", (n) -> { this.setCompleted(n.getIntegerValue()); });
        deserializerMap.put("entered", (n) -> { this.setEntered(n.getIntegerValue()); });
        deserializerMap.put("exited", (n) -> { this.setExited(n.getIntegerValue()); });
        deserializerMap.put("failed", (n) -> { this.setFailed(n.getIntegerValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("goalReached", (n) -> { this.setGoalReached(n.getIntegerValue()); });
        deserializerMap.put("to", (n) -> { this.setTo(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the from property value. The first Report day, `YYYY-MM-DD`
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFrom() {
        return this.backingStore.get("from");
    }
    /**
     * Gets the goalReached property value. Enrollments that ended in it because their goal event was recorded
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getGoalReached() {
        return this.backingStore.get("goalReached");
    }
    /**
     * Gets the to property value. The last Report day, included
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTo() {
        return this.backingStore.get("to");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("completed", this.getCompleted());
        writer.writeIntegerValue("entered", this.getEntered());
        writer.writeIntegerValue("exited", this.getExited());
        writer.writeIntegerValue("failed", this.getFailed());
        writer.writeStringValue("from", this.getFrom());
        writer.writeIntegerValue("goalReached", this.getGoalReached());
        writer.writeStringValue("to", this.getTo());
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
     * Sets the completed property value. Enrollments that walked every step and ended in it
     * @param value Value to set for the completed property.
     */
    public void setCompleted(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("completed", value);
    }
    /**
     * Sets the entered property value. Enrollments that began: their triggering Event occurred in it
     * @param value Value to set for the entered property.
     */
    public void setEntered(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("entered", value);
    }
    /**
     * Sets the exited property value. Enrollments that left early in it, for example after a matching exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
     * @param value Value to set for the exited property.
     */
    public void setExited(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("exited", value);
    }
    /**
     * Sets the failed property value. Enrollments that ended in it on a step that failed
     * @param value Value to set for the failed property.
     */
    public void setFailed(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("failed", value);
    }
    /**
     * Sets the from property value. The first Report day, `YYYY-MM-DD`
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the goalReached property value. Enrollments that ended in it because their goal event was recorded
     * @param value Value to set for the goalReached property.
     */
    public void setGoalReached(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("goalReached", value);
    }
    /**
     * Sets the to property value. The last Report day, included
     * @param value Value to set for the to property.
     */
    public void setTo(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("to", value);
    }
}
