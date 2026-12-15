package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.LocalDate;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * The local-time form of a request&apos;s schedule (ADR 0157): a date and a time of day reached in each Recipient&apos;s time zone. A time that has already come in UTC+14 is a 409 `local_time_passed` naming the earliest date the time of day can still take
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class LocalTimeScheduleInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link LocalTimeScheduleInput} and sets the default values.
     */
    public LocalTimeScheduleInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link LocalTimeScheduleInput}
     */
    @jakarta.annotation.Nonnull
    public static LocalTimeScheduleInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new LocalTimeScheduleInput();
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
     * Gets the date property value. The date the local time is on
     * @return a {@link LocalDate}
     */
    @jakarta.annotation.Nullable
    public LocalDate getDate() {
        return this.backingStore.get("date");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("date", (n) -> { this.setDate(n.getLocalDateValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(LocalTimeScheduleInputKind::forValue)); });
        deserializerMap.put("time", (n) -> { this.setTime(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link LocalTimeScheduleInputKind}
     */
    @jakarta.annotation.Nullable
    public LocalTimeScheduleInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the time property value. The local time of day, in whole minutes
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTime() {
        return this.backingStore.get("time");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeLocalDateValue("date", this.getDate());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("time", this.getTime());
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
     * Sets the date property value. The date the local time is on
     * @param value Value to set for the date property.
     */
    public void setDate(@jakarta.annotation.Nullable final LocalDate value) {
        this.backingStore.set("date", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final LocalTimeScheduleInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the time property value. The local time of day, in whole minutes
     * @param value Value to set for the time property.
     */
    public void setTime(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("time", value);
    }
}
