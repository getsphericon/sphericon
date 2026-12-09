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
 * Wait until the next moment a local time comes, on chosen weekdays or on any day, in theContact&apos;s time zone, or the Workspace time zone when the Contact has no valid one (ADR 0126)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WaitUntilTimeOfDay implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WaitUntilTimeOfDay} and sets the default values.
     */
    public WaitUntilTimeOfDay() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WaitUntilTimeOfDay}
     */
    @jakarta.annotation.Nonnull
    public static WaitUntilTimeOfDay createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WaitUntilTimeOfDay();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("form", (n) -> { this.setForm(n.getEnumValue(WaitUntilTimeOfDayForm::forValue)); });
        deserializerMap.put("localTime", (n) -> { this.setLocalTime(n.getStringValue()); });
        deserializerMap.put("weekdays", (n) -> { this.setWeekdays(n.getCollectionOfEnumValues(Weekday::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the form property value. The form property
     * @return a {@link WaitUntilTimeOfDayForm}
     */
    @jakarta.annotation.Nullable
    public WaitUntilTimeOfDayForm getForm() {
        return this.backingStore.get("form");
    }
    /**
     * Gets the localTime property value. The local time of day
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getLocalTime() {
        return this.backingStore.get("localTime");
    }
    /**
     * Gets the weekdays property value. The weekdays the local time counts on; empty is every day
     * @return a {@link java.util.List<Weekday>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<Weekday> getWeekdays() {
        return this.backingStore.get("weekdays");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("form", this.getForm());
        writer.writeStringValue("localTime", this.getLocalTime());
        writer.writeCollectionOfEnumValues("weekdays", this.getWeekdays());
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
     * Sets the form property value. The form property
     * @param value Value to set for the form property.
     */
    public void setForm(@jakarta.annotation.Nullable final WaitUntilTimeOfDayForm value) {
        this.backingStore.set("form", value);
    }
    /**
     * Sets the localTime property value. The local time of day
     * @param value Value to set for the localTime property.
     */
    public void setLocalTime(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("localTime", value);
    }
    /**
     * Sets the weekdays property value. The weekdays the local time counts on; empty is every day
     * @param value Value to set for the weekdays property.
     */
    public void setWeekdays(@jakarta.annotation.Nullable final java.util.List<Weekday> value) {
        this.backingStore.set("weekdays", value);
    }
}
