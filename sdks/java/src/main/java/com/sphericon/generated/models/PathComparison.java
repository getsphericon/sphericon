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
 * A path of a Split against the first on one figure
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PathComparison implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link PathComparison} and sets the default values.
     */
    public PathComparison() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link PathComparison}
     */
    @jakarta.annotation.Nonnull
    public static PathComparison createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new PathComparison();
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
     * Gets the control property value. The first path of the Split
     * @return a {@link ComparedPath}
     */
    @jakarta.annotation.Nullable
    public ComparedPath getControl() {
        return this.backingStore.get("control");
    }
    /**
     * Gets the difference property value. The path&apos;s value minus the control&apos;s, given while collecting too
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getDifference() {
        return this.backingStore.get("difference");
    }
    /**
     * Gets the direction property value. Whether the path is better or worse than the control; present only when `status` is `significant`
     * @return a {@link ComparisonDirection}
     */
    @jakarta.annotation.Nullable
    public ComparisonDirection getDirection() {
        return this.backingStore.get("direction");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("control", (n) -> { this.setControl(n.getObjectValue(ComparedPath::createFromDiscriminatorValue)); });
        deserializerMap.put("difference", (n) -> { this.setDifference(n.getDoubleValue()); });
        deserializerMap.put("direction", (n) -> { this.setDirection(n.getEnumValue(ComparisonDirection::forValue)); });
        deserializerMap.put("figure", (n) -> { this.setFigure(n.getEnumValue(ComparedFigure::forValue)); });
        deserializerMap.put("lower", (n) -> { this.setLower(n.getDoubleValue()); });
        deserializerMap.put("path", (n) -> { this.setPath(n.getObjectValue(ComparedPath::createFromDiscriminatorValue)); });
        deserializerMap.put("status", (n) -> { this.setStatus(n.getEnumValue(ComparisonStatus::forValue)); });
        deserializerMap.put("upper", (n) -> { this.setUpper(n.getDoubleValue()); });
        return deserializerMap;
    }
    /**
     * Gets the figure property value. What a figure of a Split&apos;s comparison is: the share of counted enrollments whose contact recordedthe goal action within the Conversion window, the share of tracked messages clicked, or therevenue per tracked message
     * @return a {@link ComparedFigure}
     */
    @jakarta.annotation.Nullable
    public ComparedFigure getFigure() {
        return this.backingStore.get("figure");
    }
    /**
     * Gets the lower property value. The lower bound of the true difference at 95% shared over the Split&apos;s comparisons; absent while the interval has no width to give (a side with under two samples, or no variance at all)
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getLower() {
        return this.backingStore.get("lower");
    }
    /**
     * Gets the path property value. The path compared with it
     * @return a {@link ComparedPath}
     */
    @jakarta.annotation.Nullable
    public ComparedPath getPath() {
        return this.backingStore.get("path");
    }
    /**
     * Gets the status property value. What a comparison says: `collecting` until each side holds 100 counted samples and 10successes, then `significant` when its interval at 95% (shared over every comparison of the Split)excludes zero, else `not_significant`. The reading stays valid however often it is read.
     * @return a {@link ComparisonStatus}
     */
    @jakarta.annotation.Nullable
    public ComparisonStatus getStatus() {
        return this.backingStore.get("status");
    }
    /**
     * Gets the upper property value. The upper bound of the true difference, absent as `lower` is
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getUpper() {
        return this.backingStore.get("upper");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("control", this.getControl());
        writer.writeDoubleValue("difference", this.getDifference());
        writer.writeEnumValue("direction", this.getDirection());
        writer.writeEnumValue("figure", this.getFigure());
        writer.writeDoubleValue("lower", this.getLower());
        writer.writeObjectValue("path", this.getPath());
        writer.writeEnumValue("status", this.getStatus());
        writer.writeDoubleValue("upper", this.getUpper());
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
     * Sets the control property value. The first path of the Split
     * @param value Value to set for the control property.
     */
    public void setControl(@jakarta.annotation.Nullable final ComparedPath value) {
        this.backingStore.set("control", value);
    }
    /**
     * Sets the difference property value. The path&apos;s value minus the control&apos;s, given while collecting too
     * @param value Value to set for the difference property.
     */
    public void setDifference(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("difference", value);
    }
    /**
     * Sets the direction property value. Whether the path is better or worse than the control; present only when `status` is `significant`
     * @param value Value to set for the direction property.
     */
    public void setDirection(@jakarta.annotation.Nullable final ComparisonDirection value) {
        this.backingStore.set("direction", value);
    }
    /**
     * Sets the figure property value. What a figure of a Split&apos;s comparison is: the share of counted enrollments whose contact recordedthe goal action within the Conversion window, the share of tracked messages clicked, or therevenue per tracked message
     * @param value Value to set for the figure property.
     */
    public void setFigure(@jakarta.annotation.Nullable final ComparedFigure value) {
        this.backingStore.set("figure", value);
    }
    /**
     * Sets the lower property value. The lower bound of the true difference at 95% shared over the Split&apos;s comparisons; absent while the interval has no width to give (a side with under two samples, or no variance at all)
     * @param value Value to set for the lower property.
     */
    public void setLower(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("lower", value);
    }
    /**
     * Sets the path property value. The path compared with it
     * @param value Value to set for the path property.
     */
    public void setPath(@jakarta.annotation.Nullable final ComparedPath value) {
        this.backingStore.set("path", value);
    }
    /**
     * Sets the status property value. What a comparison says: `collecting` until each side holds 100 counted samples and 10successes, then `significant` when its interval at 95% (shared over every comparison of the Split)excludes zero, else `not_significant`. The reading stays valid however often it is read.
     * @param value Value to set for the status property.
     */
    public void setStatus(@jakarta.annotation.Nullable final ComparisonStatus value) {
        this.backingStore.set("status", value);
    }
    /**
     * Sets the upper property value. The upper bound of the true difference, absent as `lower` is
     * @param value Value to set for the upper property.
     */
    public void setUpper(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("upper", value);
    }
}
