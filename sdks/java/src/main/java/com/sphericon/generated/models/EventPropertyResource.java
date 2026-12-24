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
 * A top-level property seen on the recent Events of an action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventPropertyResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventPropertyResource} and sets the default values.
     */
    public EventPropertyResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventPropertyResource}
     */
    @jakarta.annotation.Nonnull
    public static EventPropertyResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EventPropertyResource();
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
     * Gets the events property value. How many of the sampled Events have the property
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getEvents() {
        return this.backingStore.get("events");
    }
    /**
     * Gets the examples property value. Up to five of its most frequent values, the most frequent first: short texts, numbers and booleans that at least two of the sampled Events share. Empty when no value repeats, as with an order&apos;s number
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getExamples() {
        return this.backingStore.get("examples");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("events", (n) -> { this.setEvents(n.getIntegerValue()); });
        deserializerMap.put("examples", (n) -> { this.setExamples(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("key", (n) -> { this.setKey(n.getStringValue()); });
        deserializerMap.put("types", (n) -> { this.setTypes(n.getCollectionOfEnumValues(EventPropertyType::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the key property value. The property&apos;s key
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getKey() {
        return this.backingStore.get("key");
    }
    /**
     * Gets the types property value. Every type its values had, the most frequent first. A test of another type never holds
     * @return a {@link java.util.List<EventPropertyType>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<EventPropertyType> getTypes() {
        return this.backingStore.get("types");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("events", this.getEvents());
        writer.writeCollectionOfPrimitiveValues("examples", this.getExamples());
        writer.writeStringValue("key", this.getKey());
        writer.writeCollectionOfEnumValues("types", this.getTypes());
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
     * Sets the events property value. How many of the sampled Events have the property
     * @param value Value to set for the events property.
     */
    public void setEvents(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("events", value);
    }
    /**
     * Sets the examples property value. Up to five of its most frequent values, the most frequent first: short texts, numbers and booleans that at least two of the sampled Events share. Empty when no value repeats, as with an order&apos;s number
     * @param value Value to set for the examples property.
     */
    public void setExamples(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("examples", value);
    }
    /**
     * Sets the key property value. The property&apos;s key
     * @param value Value to set for the key property.
     */
    public void setKey(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("key", value);
    }
    /**
     * Sets the types property value. Every type its values had, the most frequent first. A test of another type never holds
     * @param value Value to set for the types property.
     */
    public void setTypes(@jakarta.annotation.Nullable final java.util.List<EventPropertyType> value) {
        this.backingStore.set("types", value);
    }
}
