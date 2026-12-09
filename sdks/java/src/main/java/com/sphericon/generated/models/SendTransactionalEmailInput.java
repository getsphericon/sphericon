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
 * Send a single transactional email by rendering a referenced template.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SendTransactionalEmailInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SendTransactionalEmailInput} and sets the default values.
     */
    public SendTransactionalEmailInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setTrack(false);
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SendTransactionalEmailInput}
     */
    @jakarta.annotation.Nonnull
    public static SendTransactionalEmailInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SendTransactionalEmailInput();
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
     * Gets the destination property value. The destination email address
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getStringValue()); });
        deserializerMap.put("templateId", (n) -> { this.setTemplateId(n.getStringValue()); });
        deserializerMap.put("track", (n) -> { this.setTrack(n.getBooleanValue()); });
        deserializerMap.put("variables", (n) -> { this.setVariables(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the templateId property value. The Template to render at send time (bound by reference, not copied)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTemplateId() {
        return this.backingStore.get("templateId");
    }
    /**
     * Gets the track property value. Track opens and clicks of this message (default false). The email then carries an openpixel and its links are rewritten; it stays transactional: no unsubscribe link, the sameeligibility and Suppression. Events attach to the Contact the address resolves to, elseare kept by address.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getTrack() {
        return this.backingStore.get("track");
    }
    /**
     * Gets the variables property value. Per-call variables merged into the template&apos;s subject and body (Liquid `{{ }}`)
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getVariables() {
        return this.backingStore.get("variables");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("destination", this.getDestination());
        writer.writeStringValue("templateId", this.getTemplateId());
        writer.writeBooleanValue("track", this.getTrack());
        writer.writeObjectValue("variables", this.getVariables());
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
     * Sets the destination property value. The destination email address
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the templateId property value. The Template to render at send time (bound by reference, not copied)
     * @param value Value to set for the templateId property.
     */
    public void setTemplateId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("templateId", value);
    }
    /**
     * Sets the track property value. Track opens and clicks of this message (default false). The email then carries an openpixel and its links are rewritten; it stays transactional: no unsubscribe link, the sameeligibility and Suppression. Events attach to the Contact the address resolves to, elseare kept by address.
     * @param value Value to set for the track property.
     */
    public void setTrack(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("track", value);
    }
    /**
     * Sets the variables property value. Per-call variables merged into the template&apos;s subject and body (Liquid `{{ }}`)
     * @param value Value to set for the variables property.
     */
    public void setVariables(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("variables", value);
    }
}
