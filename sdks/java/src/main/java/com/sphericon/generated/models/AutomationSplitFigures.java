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
 * A Split of one version, its paths compared with the first (ADR 0192). The figures are those ofthat version&apos;s enrollments alone
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationSplitFigures implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationSplitFigures} and sets the default values.
     */
    public AutomationSplitFigures() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationSplitFigures}
     */
    @jakarta.annotation.Nonnull
    public static AutomationSplitFigures createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationSplitFigures();
    }
    /**
     * Gets the absent property value. The figures not given, each with its reason
     * @return a {@link java.util.List<AbsentFigure>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AbsentFigure> getAbsent() {
        return this.backingStore.get("absent");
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
     * Gets the comparisons property value. Each path other than the first against it, on every figure given
     * @return a {@link java.util.List<PathComparison>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<PathComparison> getComparisons() {
        return this.backingStore.get("comparisons");
    }
    /**
     * Gets the conversionWindowDays property value. How long after an enrollment passes the Split its goal still counts for its path, in days
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getConversionWindowDays() {
        return this.backingStore.get("conversionWindowDays");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("absent", (n) -> { this.setAbsent(n.getCollectionOfObjectValues(AbsentFigure::createFromDiscriminatorValue)); });
        deserializerMap.put("comparisons", (n) -> { this.setComparisons(n.getCollectionOfObjectValues(PathComparison::createFromDiscriminatorValue)); });
        deserializerMap.put("conversionWindowDays", (n) -> { this.setConversionWindowDays(n.getIntegerValue()); });
        deserializerMap.put("paths", (n) -> { this.setPaths(n.getCollectionOfObjectValues(AutomationSplitPathFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("stepId", (n) -> { this.setStepId(n.getUUIDValue()); });
        deserializerMap.put("version", (n) -> { this.setVersion(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the paths property value. The Split&apos;s paths in order, the control first
     * @return a {@link java.util.List<AutomationSplitPathFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationSplitPathFigures> getPaths() {
        return this.backingStore.get("paths");
    }
    /**
     * Gets the stepId property value. The Split&apos;s Step id, the same in every version
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getStepId() {
        return this.backingStore.get("stepId");
    }
    /**
     * Gets the version property value. The version&apos;s number
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getVersion() {
        return this.backingStore.get("version");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("absent", this.getAbsent());
        writer.writeCollectionOfObjectValues("comparisons", this.getComparisons());
        writer.writeIntegerValue("conversionWindowDays", this.getConversionWindowDays());
        writer.writeCollectionOfObjectValues("paths", this.getPaths());
        writer.writeUUIDValue("stepId", this.getStepId());
        writer.writeIntegerValue("version", this.getVersion());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the absent property value. The figures not given, each with its reason
     * @param value Value to set for the absent property.
     */
    public void setAbsent(@jakarta.annotation.Nullable final java.util.List<AbsentFigure> value) {
        this.backingStore.set("absent", value);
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
     * Sets the comparisons property value. Each path other than the first against it, on every figure given
     * @param value Value to set for the comparisons property.
     */
    public void setComparisons(@jakarta.annotation.Nullable final java.util.List<PathComparison> value) {
        this.backingStore.set("comparisons", value);
    }
    /**
     * Sets the conversionWindowDays property value. How long after an enrollment passes the Split its goal still counts for its path, in days
     * @param value Value to set for the conversionWindowDays property.
     */
    public void setConversionWindowDays(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("conversionWindowDays", value);
    }
    /**
     * Sets the paths property value. The Split&apos;s paths in order, the control first
     * @param value Value to set for the paths property.
     */
    public void setPaths(@jakarta.annotation.Nullable final java.util.List<AutomationSplitPathFigures> value) {
        this.backingStore.set("paths", value);
    }
    /**
     * Sets the stepId property value. The Split&apos;s Step id, the same in every version
     * @param value Value to set for the stepId property.
     */
    public void setStepId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("stepId", value);
    }
    /**
     * Sets the version property value. The version&apos;s number
     * @param value Value to set for the version property.
     */
    public void setVersion(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("version", value);
    }
}
