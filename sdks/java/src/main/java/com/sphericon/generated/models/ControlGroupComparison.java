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
 * One figure of a Control group period, for the Control group and for the rest of the Contacts:the difference is the rest&apos;s minus the Control group&apos;s, which is what the marketing adds, withits 95% confidence interval
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ControlGroupComparison implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ControlGroupComparison} and sets the default values.
     */
    public ControlGroupComparison() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ControlGroupComparison}
     */
    @jakarta.annotation.Nonnull
    public static ControlGroupComparison createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ControlGroupComparison();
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
     * Gets the controlGroup property value. The figure over the Contacts of the Control group
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getControlGroup() {
        return this.backingStore.get("controlGroup");
    }
    /**
     * Gets the difference property value. `rest` minus `controlGroup`
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getDifference() {
        return this.backingStore.get("difference");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("controlGroup", (n) -> { this.setControlGroup(n.getDoubleValue()); });
        deserializerMap.put("difference", (n) -> { this.setDifference(n.getDoubleValue()); });
        deserializerMap.put("lower", (n) -> { this.setLower(n.getDoubleValue()); });
        deserializerMap.put("rest", (n) -> { this.setRest(n.getDoubleValue()); });
        deserializerMap.put("upper", (n) -> { this.setUpper(n.getDoubleValue()); });
        return deserializerMap;
    }
    /**
     * Gets the lower property value. The lower end of the difference&apos;s 95% confidence interval; null while either group has fewerthan two Contacts
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getLower() {
        return this.backingStore.get("lower");
    }
    /**
     * Gets the rest property value. The figure over every other Contact
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getRest() {
        return this.backingStore.get("rest");
    }
    /**
     * Gets the upper property value. The upper end of the difference&apos;s 95% confidence interval; null while either group has fewerthan two Contacts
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
        writer.writeDoubleValue("controlGroup", this.getControlGroup());
        writer.writeDoubleValue("difference", this.getDifference());
        writer.writeDoubleValue("lower", this.getLower());
        writer.writeDoubleValue("rest", this.getRest());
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
     * Sets the controlGroup property value. The figure over the Contacts of the Control group
     * @param value Value to set for the controlGroup property.
     */
    public void setControlGroup(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("controlGroup", value);
    }
    /**
     * Sets the difference property value. `rest` minus `controlGroup`
     * @param value Value to set for the difference property.
     */
    public void setDifference(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("difference", value);
    }
    /**
     * Sets the lower property value. The lower end of the difference&apos;s 95% confidence interval; null while either group has fewerthan two Contacts
     * @param value Value to set for the lower property.
     */
    public void setLower(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("lower", value);
    }
    /**
     * Sets the rest property value. The figure over every other Contact
     * @param value Value to set for the rest property.
     */
    public void setRest(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("rest", value);
    }
    /**
     * Sets the upper property value. The upper end of the difference&apos;s 95% confidence interval; null while either group has fewerthan two Contacts
     * @param value Value to set for the upper property.
     */
    public void setUpper(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("upper", value);
    }
}
