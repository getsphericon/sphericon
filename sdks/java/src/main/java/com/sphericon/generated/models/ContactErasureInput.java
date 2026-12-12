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
 * The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ContactErasureInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ContactErasureInput} and sets the default values.
     */
    public ContactErasureInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ContactErasureInput}
     */
    @jakarta.annotation.Nonnull
    public static ContactErasureInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ContactErasureInput();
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
     * Gets the email property value. The email address to erase (also anonymizes delivery records to an address that never had a contact)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("email", (n) -> { this.setEmail(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("visitorId", (n) -> { this.setVisitorId(n.getStringValue()); });
        deserializerMap.put("visitorNamespace", (n) -> { this.setVisitorNamespace(n.getEnumValue(VisitorNamespace::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The contact&apos;s id
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the visitorId property value. The anonymous visitor id to erase: an anonymous visitor and its events
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getVisitorId() {
        return this.backingStore.get("visitorId");
    }
    /**
     * Gets the visitorNamespace property value. Whose id `visitorId` is: the tracker&apos;s (the default) or a customer data platform&apos;s. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing
     * @return a {@link VisitorNamespace}
     */
    @jakarta.annotation.Nullable
    public VisitorNamespace getVisitorNamespace() {
        return this.backingStore.get("visitorNamespace");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("email", this.getEmail());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("visitorId", this.getVisitorId());
        writer.writeEnumValue("visitorNamespace", this.getVisitorNamespace());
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
     * Sets the email property value. The email address to erase (also anonymizes delivery records to an address that never had a contact)
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the id property value. The contact&apos;s id
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the visitorId property value. The anonymous visitor id to erase: an anonymous visitor and its events
     * @param value Value to set for the visitorId property.
     */
    public void setVisitorId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("visitorId", value);
    }
    /**
     * Sets the visitorNamespace property value. Whose id `visitorId` is: the tracker&apos;s (the default) or a customer data platform&apos;s. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing
     * @param value Value to set for the visitorNamespace property.
     */
    public void setVisitorNamespace(@jakarta.annotation.Nullable final VisitorNamespace value) {
        this.backingStore.set("visitorNamespace", value);
    }
}
