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
 * Request body for recording events one by one with per-item results
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RecordEventsBatchInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RecordEventsBatchInput} and sets the default values.
     */
    public RecordEventsBatchInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RecordEventsBatchInput}
     */
    @jakarta.annotation.Nonnull
    public static RecordEventsBatchInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new RecordEventsBatchInput();
    }
    /**
     * Gets the backfill property value. Load history: the events are only recorded, so segments see them but no Automationenrolls on them and no webhook endpoint receives them. Use it to bring the events ofan earlier system into a new setup. Defaults to false.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getBackfill() {
        return this.backingStore.get("backfill");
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
     * Gets the events property value. Events to record, at most 1000
     * @return a {@link java.util.List<EventInput>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<EventInput> getEvents() {
        return this.backingStore.get("events");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("backfill", (n) -> { this.setBackfill(n.getBooleanValue()); });
        deserializerMap.put("events", (n) -> { this.setEvents(n.getCollectionOfObjectValues(EventInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeBooleanValue("backfill", this.getBackfill());
        writer.writeCollectionOfObjectValues("events", this.getEvents());
    }
    /**
     * Sets the backfill property value. Load history: the events are only recorded, so segments see them but no Automationenrolls on them and no webhook endpoint receives them. Use it to bring the events ofan earlier system into a new setup. Defaults to false.
     * @param value Value to set for the backfill property.
     */
    public void setBackfill(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("backfill", value);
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
     * Sets the events property value. Events to record, at most 1000
     * @param value Value to set for the events property.
     */
    public void setEvents(@jakarta.annotation.Nullable final java.util.List<EventInput> value) {
        this.backingStore.set("events", value);
    }
}
