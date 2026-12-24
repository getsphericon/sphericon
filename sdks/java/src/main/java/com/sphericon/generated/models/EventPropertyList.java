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
 * The properties of an Event action, the most frequent first. A hint drawn from its last Events, never a schema: an Event may carry others
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventPropertyList implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventPropertyList} and sets the default values.
     */
    public EventPropertyList() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventPropertyList}
     */
    @jakarta.annotation.Nonnull
    public static EventPropertyList createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EventPropertyList();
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
        deserializerMap.put("items", (n) -> { this.setItems(n.getCollectionOfObjectValues(EventPropertyResource::createFromDiscriminatorValue)); });
        deserializerMap.put("sampledEvents", (n) -> { this.setSampledEvents(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the items property value. Every item of the set
     * @return a {@link java.util.List<EventPropertyResource>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<EventPropertyResource> getItems() {
        return this.backingStore.get("items");
    }
    /**
     * Gets the sampledEvents property value. How many Events were read: the action&apos;s last 50 by when they happened, or all of them when it has fewer. 0 when the action was never recorded
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSampledEvents() {
        return this.backingStore.get("sampledEvents");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("items", this.getItems());
        writer.writeIntegerValue("sampledEvents", this.getSampledEvents());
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
     * Sets the items property value. Every item of the set
     * @param value Value to set for the items property.
     */
    public void setItems(@jakarta.annotation.Nullable final java.util.List<EventPropertyResource> value) {
        this.backingStore.set("items", value);
    }
    /**
     * Sets the sampledEvents property value. How many Events were read: the action&apos;s last 50 by when they happened, or all of them when it has fewer. 0 when the action was never recorded
     * @param value Value to set for the sampledEvents property.
     */
    public void setSampledEvents(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("sampledEvents", value);
    }
}
