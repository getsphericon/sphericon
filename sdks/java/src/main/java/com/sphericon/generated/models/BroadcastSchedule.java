package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.LocalDate;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * A Broadcast&apos;s schedule, by `kind`: the moment it sends at, or the local time it sends at in each Recipient&apos;s time zone (ADR 0157)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BroadcastSchedule implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BroadcastSchedule} and sets the default values.
     */
    public BroadcastSchedule() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BroadcastSchedule}
     */
    @jakarta.annotation.Nonnull
    public static BroadcastSchedule createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new BroadcastSchedule();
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
     * Gets the at property value. The instant the broadcast sends at
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getAt() {
        return this.backingStore.get("at");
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
     * Gets the endsAt property value. When the send ends: the moment the time comes in UTC12, the last time zone to reach it. A send held or paced later ends later
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getEndsAt() {
        return this.backingStore.get("endsAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("at", (n) -> { this.setAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("date", (n) -> { this.setDate(n.getLocalDateValue()); });
        deserializerMap.put("endsAt", (n) -> { this.setEndsAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(BroadcastScheduleKind::forValue)); });
        deserializerMap.put("startsAt", (n) -> { this.setStartsAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("time", (n) -> { this.setTime(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link BroadcastScheduleKind}
     */
    @jakarta.annotation.Nullable
    public BroadcastScheduleKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the startsAt property value. When the send starts: the moment the time comes in UTC+14, the first time zone to reach it. The plan runs then
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getStartsAt() {
        return this.backingStore.get("startsAt");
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
        writer.writeOffsetDateTimeValue("at", this.getAt());
        writer.writeLocalDateValue("date", this.getDate());
        writer.writeOffsetDateTimeValue("endsAt", this.getEndsAt());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeOffsetDateTimeValue("startsAt", this.getStartsAt());
        writer.writeStringValue("time", this.getTime());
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
     * Sets the at property value. The instant the broadcast sends at
     * @param value Value to set for the at property.
     */
    public void setAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("at", value);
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
     * Sets the endsAt property value. When the send ends: the moment the time comes in UTC12, the last time zone to reach it. A send held or paced later ends later
     * @param value Value to set for the endsAt property.
     */
    public void setEndsAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("endsAt", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final BroadcastScheduleKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the startsAt property value. When the send starts: the moment the time comes in UTC+14, the first time zone to reach it. The plan runs then
     * @param value Value to set for the startsAt property.
     */
    public void setStartsAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("startsAt", value);
    }
    /**
     * Sets the time property value. The local time of day, in whole minutes
     * @param value Value to set for the time property.
     */
    public void setTime(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("time", value);
    }
}
