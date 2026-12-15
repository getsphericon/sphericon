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
 * One path of a Split over the version read
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationSplitPathFigures implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationSplitPathFigures} and sets the default values.
     */
    public AutomationSplitPathFigures() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationSplitPathFigures}
     */
    @jakarta.annotation.Nonnull
    public static AutomationSplitPathFigures createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationSplitPathFigures();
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
     * Gets the conversions property value. Counted enrollments whose contact recorded the version&apos;s goal action within the Conversion window after leaving the Split, whatever the enrollment did afterwards. Absent when the version has no goal
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getConversions() {
        return this.backingStore.get("conversions");
    }
    /**
     * Gets the counted property value. Enrollments among them that left the Split at least the Conversion window ago: the ones read
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCounted() {
        return this.backingStore.get("counted");
    }
    /**
     * Gets the enrollments property value. Enrollments of the version that took the path
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getEnrollments() {
        return this.backingStore.get("enrollments");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("conversions", (n) -> { this.setConversions(n.getIntegerValue()); });
        deserializerMap.put("counted", (n) -> { this.setCounted(n.getIntegerValue()); });
        deserializerMap.put("enrollments", (n) -> { this.setEnrollments(n.getIntegerValue()); });
        deserializerMap.put("pathId", (n) -> { this.setPathId(n.getUUIDValue()); });
        return deserializerMap;
    }
    /**
     * Gets the pathId property value. The path&apos;s id, the same in every version that has it
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getPathId() {
        return this.backingStore.get("pathId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("conversions", this.getConversions());
        writer.writeIntegerValue("counted", this.getCounted());
        writer.writeIntegerValue("enrollments", this.getEnrollments());
        writer.writeUUIDValue("pathId", this.getPathId());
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
     * Sets the conversions property value. Counted enrollments whose contact recorded the version&apos;s goal action within the Conversion window after leaving the Split, whatever the enrollment did afterwards. Absent when the version has no goal
     * @param value Value to set for the conversions property.
     */
    public void setConversions(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("conversions", value);
    }
    /**
     * Sets the counted property value. Enrollments among them that left the Split at least the Conversion window ago: the ones read
     * @param value Value to set for the counted property.
     */
    public void setCounted(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("counted", value);
    }
    /**
     * Sets the enrollments property value. Enrollments of the version that took the path
     * @param value Value to set for the enrollments property.
     */
    public void setEnrollments(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("enrollments", value);
    }
    /**
     * Sets the pathId property value. The path&apos;s id, the same in every version that has it
     * @param value Value to set for the pathId property.
     */
    public void setPathId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("pathId", value);
    }
}
