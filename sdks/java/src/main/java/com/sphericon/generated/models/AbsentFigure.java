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
 * A figure of a Split the comparison does not give, and why
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AbsentFigure implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AbsentFigure} and sets the default values.
     */
    public AbsentFigure() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AbsentFigure}
     */
    @jakarta.annotation.Nonnull
    public static AbsentFigure createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AbsentFigure();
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("figure", (n) -> { this.setFigure(n.getEnumValue(ComparedFigure::forValue)); });
        deserializerMap.put("reason", (n) -> { this.setReason(n.getEnumValue(AbsentFigureReason::forValue)); });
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
     * Gets the reason property value. Why a figure of a Split is not given
     * @return a {@link AbsentFigureReason}
     */
    @jakarta.annotation.Nullable
    public AbsentFigureReason getReason() {
        return this.backingStore.get("reason");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("figure", this.getFigure());
        writer.writeEnumValue("reason", this.getReason());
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
     * Sets the figure property value. What a figure of a Split&apos;s comparison is: the share of counted enrollments whose contact recordedthe goal action within the Conversion window, the share of tracked messages clicked, or therevenue per tracked message
     * @param value Value to set for the figure property.
     */
    public void setFigure(@jakarta.annotation.Nullable final ComparedFigure value) {
        this.backingStore.set("figure", value);
    }
    /**
     * Sets the reason property value. Why a figure of a Split is not given
     * @param value Value to set for the reason property.
     */
    public void setReason(@jakarta.annotation.Nullable final AbsentFigureReason value) {
        this.backingStore.set("reason", value);
    }
}
