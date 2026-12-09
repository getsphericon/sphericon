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
 * An automation&apos;s results over a period of Report days, read from its enrollments, with theperiod just before it to compare with
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationResults implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationResults} and sets the default values.
     */
    public AutomationResults() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationResults}
     */
    @jakarta.annotation.Nonnull
    public static AutomationResults createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationResults();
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
     * Gets the current property value. The period ending today
     * @return a {@link AutomationPeriodResults}
     */
    @jakarta.annotation.Nullable
    public AutomationPeriodResults getCurrent() {
        return this.backingStore.get("current");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("current", (n) -> { this.setCurrent(n.getObjectValue(AutomationPeriodResults::createFromDiscriminatorValue)); });
        deserializerMap.put("period", (n) -> { this.setPeriod(n.getEnumValue(AutomationReportPeriod::forValue)); });
        deserializerMap.put("previous", (n) -> { this.setPrevious(n.getObjectValue(AutomationPeriodResults::createFromDiscriminatorValue)); });
        deserializerMap.put("series", (n) -> { this.setSeries(n.getCollectionOfObjectValues(AutomationResultsPoint::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the period property value. The period the results are read over
     * @return a {@link AutomationReportPeriod}
     */
    @jakarta.annotation.Nullable
    public AutomationReportPeriod getPeriod() {
        return this.backingStore.get("period");
    }
    /**
     * Gets the previous property value. As many Report days just before it
     * @return a {@link AutomationPeriodResults}
     */
    @jakarta.annotation.Nullable
    public AutomationPeriodResults getPrevious() {
        return this.backingStore.get("previous");
    }
    /**
     * Gets the series property value. The current period by Report day, oldest first, a day with nothing at zero
     * @return a {@link java.util.List<AutomationResultsPoint>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationResultsPoint> getSeries() {
        return this.backingStore.get("series");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("current", this.getCurrent());
        writer.writeEnumValue("period", this.getPeriod());
        writer.writeObjectValue("previous", this.getPrevious());
        writer.writeCollectionOfObjectValues("series", this.getSeries());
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
     * Sets the current property value. The period ending today
     * @param value Value to set for the current property.
     */
    public void setCurrent(@jakarta.annotation.Nullable final AutomationPeriodResults value) {
        this.backingStore.set("current", value);
    }
    /**
     * Sets the period property value. The period the results are read over
     * @param value Value to set for the period property.
     */
    public void setPeriod(@jakarta.annotation.Nullable final AutomationReportPeriod value) {
        this.backingStore.set("period", value);
    }
    /**
     * Sets the previous property value. As many Report days just before it
     * @param value Value to set for the previous property.
     */
    public void setPrevious(@jakarta.annotation.Nullable final AutomationPeriodResults value) {
        this.backingStore.set("previous", value);
    }
    /**
     * Sets the series property value. The current period by Report day, oldest first, a day with nothing at zero
     * @param value Value to set for the series property.
     */
    public void setSeries(@jakarta.annotation.Nullable final java.util.List<AutomationResultsPoint> value) {
        this.backingStore.set("series", value);
    }
}
