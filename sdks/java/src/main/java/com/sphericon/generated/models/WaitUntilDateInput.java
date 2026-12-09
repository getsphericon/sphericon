package com.sphericon.generated.models;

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
 * Wait until the next occurrence of a date the Contact holds, as a request writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WaitUntilDateInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WaitUntilDateInput} and sets the default values.
     */
    public WaitUntilDateInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WaitUntilDateInput}
     */
    @jakarta.annotation.Nonnull
    public static WaitUntilDateInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WaitUntilDateInput();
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
     * Gets the field property value. The date the occurrences come from: the birthday, or a datetime Custom field of theWorkspace&apos;s catalogue
     * @return a {@link DateFieldInput}
     */
    @jakarta.annotation.Nullable
    public DateFieldInput getField() {
        return this.backingStore.get("field");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("field", (n) -> { this.setField(n.getObjectValue(DateFieldInput::createFromDiscriminatorValue)); });
        deserializerMap.put("form", (n) -> { this.setForm(n.getEnumValue(WaitUntilDateInputForm::forValue)); });
        deserializerMap.put("localTime", (n) -> { this.setLocalTime(n.getStringValue()); });
        deserializerMap.put("offsetDays", (n) -> { this.setOffsetDays(n.getIntegerValue()); });
        deserializerMap.put("recurrence", (n) -> { this.setRecurrence(n.getEnumValue(DateRecurrence::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the form property value. The form property
     * @return a {@link WaitUntilDateInputForm}
     */
    @jakarta.annotation.Nullable
    public WaitUntilDateInputForm getForm() {
        return this.backingStore.get("form");
    }
    /**
     * Gets the localTime property value. The time of day of each occurrence, `HH:MM`, in the Contact&apos;s time zone
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getLocalTime() {
        return this.backingStore.get("localTime");
    }
    /**
     * Gets the offsetDays property value. Days before (negative) or after the date, within 365
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getOffsetDays() {
        return this.backingStore.get("offsetDays");
    }
    /**
     * Gets the recurrence property value. Every year, or once; the birthday is only yearly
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
     * Sets the field property value. The date the occurrences come from: the birthday, or a datetime Custom field of theWorkspace&apos;s catalogue
     * @param value Value to set for the field property.
     */
    public void setField(@jakarta.annotation.Nullable final DateFieldInput value) {
        this.backingStore.set("field", value);
    }
    /**
     * Sets the form property value. The form property
     * @param value Value to set for the form property.
     */
    public void setForm(@jakarta.annotation.Nullable final WaitUntilDateInputForm value) {
        this.backingStore.set("form", value);
    }
    /**
     * Sets the localTime property value. The time of day of each occurrence, `HH:MM`, in the Contact&apos;s time zone
     * @param value Value to set for the localTime property.
     */
    public void setLocalTime(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("localTime", value);
    }
    /**
     * Sets the offsetDays property value. Days before (negative) or after the date, within 365
     * @param value Value to set for the offsetDays property.
     */
    public void setOffsetDays(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("offsetDays", value);
    }
    /**
     * Sets the recurrence property value. Every year, or once; the birthday is only yearly
     * @param value Value to set for the recurrence property.
     */
    public void setRecurrence(@jakarta.annotation.Nullable final DateRecurrence value) {
        this.backingStore.set("recurrence", value);
    }
}
