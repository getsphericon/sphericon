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
 * Request body for rendering an HTTP step&apos;s body for a Contact
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class DryRunHttpStepInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link DryRunHttpStepInput} and sets the default values.
     */
    public DryRunHttpStepInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link DryRunHttpStepInput}
     */
    @jakarta.annotation.Nonnull
    public static DryRunHttpStepInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new DryRunHttpStepInput();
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
     * Gets the body property value. The Liquid JSON body to render. No Enrollment stands behind a dry run, so `event` is empty
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBody() {
        return this.backingStore.get("body");
    }
    /**
     * Gets the contactId property value. The Contact whose values fill the template
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("body", (n) -> { this.setBody(n.getStringValue()); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("body", this.getBody());
        writer.writeStringValue("contactId", this.getContactId());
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
     * Sets the body property value. The Liquid JSON body to render. No Enrollment stands behind a dry run, so `event` is empty
     * @param value Value to set for the body property.
     */
    public void setBody(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("body", value);
    }
    /**
     * Sets the contactId property value. The Contact whose values fill the template
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("contactId", value);
    }
}
