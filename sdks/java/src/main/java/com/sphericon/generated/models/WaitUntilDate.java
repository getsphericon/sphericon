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
 * Wait until the next occurrence of a date the Contact holds (ADR 0126), at or after the momentthe Enrollment reaches the Step: `offsetDays` before or after the date, at `localTime` in theContact&apos;s time zone, or the Workspace time zone when the Contact has no valid one. A yearly datewaits for its next anniversary, from the year after the date&apos;s own; a once date for the dateitself. When there is no such moment within 366 days the Enrollment goes on at once, and thereport counts why: the moment has passed (`past`), the Contact holds no date in the field(`no_date`), or it lies more than 366 days ahead (`beyond_bound`).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WaitUntilDate implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WaitUntilDate} and sets the default values.
     */
    public WaitUntilDate() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WaitUntilDate}
     */
    @jakarta.annotation.Nonnull
    public static WaitUntilDate createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WaitUntilDate();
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
     * Gets the field property value. The date the occurrences come from
     * @return a {@link DateField}
     */
    @jakarta.annotation.Nullable
    public DateField getField() {
        return this.backingStore.get("field");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("field", (n) -> { this.setField(n.getObjectValue(DateField::createFromDiscriminatorValue)); });
        deserializerMap.put("form", (n) -> { this.setForm(n.getEnumValue(WaitUntilDateForm::forValue)); });
        deserializerMap.put("localTime", (n) -> { this.setLocalTime(n.getStringValue()); });
        deserializerMap.put("offsetDays", (n) -> { this.setOffsetDays(n.getIntegerValue()); });
        deserializerMap.put("recurrence", (n) -> { this.setRecurrence(n.getEnumValue(DateRecurrence::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the form property value. The form property
     * @return a {@link WaitUntilDateForm}
     */
    @jakarta.annotation.Nullable
    public WaitUntilDateForm getForm() {
        return this.backingStore.get("form");
    }
    /**
     * Gets the localTime property value. The time of day of each occurrence, in the Contact&apos;s time zone
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getLocalTime() {
        return this.backingStore.get("localTime");
    }
    /**
     * Gets the offsetDays property value. Days before (negative) or after the date
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getOffsetDays() {
        return this.backingStore.get("offsetDays");
    }
    /**
     * Gets the recurrence property value. Every year, or once
     * @return a {@link DateRecurrence}
     */
    @jakarta.annotation.Nullable
    public DateRecurrence getRecurrence() {
        return this.backingStore.get("recurrence");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("field", this.getField());
        writer.writeEnumValue("form", this.getForm());
        writer.writeStringValue("localTime", this.getLocalTime());
        writer.writeIntegerValue("offsetDays", this.getOffsetDays());
        writer.writeEnumValue("recurrence", this.getRecurrence());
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
     * Sets the field property value. The date the occurrences come from
     * @param value Value to set for the field property.
     */
    public void setField(@jakarta.annotation.Nullable final DateField value) {
        this.backingStore.set("field", value);
    }
    /**
     * Sets the form property value. The form property
     * @param value Value to set for the form property.
     */
    public void setForm(@jakarta.annotation.Nullable final WaitUntilDateForm value) {
        this.backingStore.set("form", value);
    }
    /**
     * Sets the localTime property value. The time of day of each occurrence, in the Contact&apos;s time zone
     * @param value Value to set for the localTime property.
     */
    public void setLocalTime(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("localTime", value);
    }
    /**
     * Sets the offsetDays property value. Days before (negative) or after the date
     * @param value Value to set for the offsetDays property.
     */
    public void setOffsetDays(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("offsetDays", value);
    }
    /**
     * Sets the recurrence property value. Every year, or once
     * @param value Value to set for the recurrence property.
     */
    public void setRecurrence(@jakarta.annotation.Nullable final DateRecurrence value) {
        this.backingStore.set("recurrence", value);
    }
}
