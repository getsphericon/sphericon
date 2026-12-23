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
 * Request body for upserting contacts in batch
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UpsertContactsInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link UpsertContactsInput} and sets the default values.
     */
    public UpsertContactsInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link UpsertContactsInput}
     */
    @jakarta.annotation.Nonnull
    public static UpsertContactsInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new UpsertContactsInput();
    }
    /**
     * Gets the backfill property value. Load history: the contacts, their tags and their consent are written as in any other call, butthe events this records are history, so segments see them and no Automation, Rule or webhookendpoint reacts to them. Use it to bring the contacts of an earlier system into a new setup,then their events with `backfill` on `POST /events`. Defaults to false.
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
     * Gets the contacts property value. Contacts to upsert, at most 1000
     * @return a {@link java.util.List<UpsertContactInput>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<UpsertContactInput> getContacts() {
        return this.backingStore.get("contacts");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("backfill", (n) -> { this.setBackfill(n.getBooleanValue()); });
        deserializerMap.put("contacts", (n) -> { this.setContacts(n.getCollectionOfObjectValues(UpsertContactInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeBooleanValue("backfill", this.getBackfill());
        writer.writeCollectionOfObjectValues("contacts", this.getContacts());
    }
    /**
     * Sets the backfill property value. Load history: the contacts, their tags and their consent are written as in any other call, butthe events this records are history, so segments see them and no Automation, Rule or webhookendpoint reacts to them. Use it to bring the contacts of an earlier system into a new setup,then their events with `backfill` on `POST /events`. Defaults to false.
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
     * Sets the contacts property value. Contacts to upsert, at most 1000
     * @param value Value to set for the contacts property.
     */
    public void setContacts(@jakarta.annotation.Nullable final java.util.List<UpsertContactInput> value) {
        this.backingStore.set("contacts", value);
    }
}
