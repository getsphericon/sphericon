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
 * A page of a list read by number, with the exact totals of the list. A page past the last onehas no `items` and the same totals. Its query carries TypeSpec&apos;s page-number paging decorators,so an operation marked `@list` that answers it and spreads `NumberedQuery` is one an SDK generatorcan page through.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class StoreOrderEventHistory implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link StoreOrderEventHistory} and sets the default values.
     */
    public StoreOrderEventHistory() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link StoreOrderEventHistory}
     */
    @jakarta.annotation.Nonnull
    public static StoreOrderEventHistory createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new StoreOrderEventHistory();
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
        deserializerMap.put("items", (n) -> { this.setItems(n.getCollectionOfObjectValues(StoreOrderEvent::createFromDiscriminatorValue)); });
        deserializerMap.put("totalItems", (n) -> { this.setTotalItems(n.getIntegerValue()); });
        deserializerMap.put("totalPages", (n) -> { this.setTotalPages(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the items property value. The items of the page, in the order of the list
     * @return a {@link java.util.List<StoreOrderEvent>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<StoreOrderEvent> getItems() {
        return this.backingStore.get("items");
    }
    /**
     * Gets the totalItems property value. How many items the whole list holds, whatever the page
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getTotalItems() {
        return this.backingStore.get("totalItems");
    }
    /**
     * Gets the totalPages property value. How many pages the list holds at this `pageSize`; 0 for an empty list
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getTotalPages() {
        return this.backingStore.get("totalPages");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("items", this.getItems());
        writer.writeIntegerValue("totalItems", this.getTotalItems());
        writer.writeIntegerValue("totalPages", this.getTotalPages());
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
     * Sets the items property value. The items of the page, in the order of the list
     * @param value Value to set for the items property.
     */
    public void setItems(@jakarta.annotation.Nullable final java.util.List<StoreOrderEvent> value) {
        this.backingStore.set("items", value);
    }
    /**
     * Sets the totalItems property value. How many items the whole list holds, whatever the page
     * @param value Value to set for the totalItems property.
     */
    public void setTotalItems(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("totalItems", value);
    }
    /**
     * Sets the totalPages property value. How many pages the list holds at this `pageSize`; 0 for an empty list
     * @param value Value to set for the totalPages property.
     */
    public void setTotalPages(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("totalPages", value);
    }
}
