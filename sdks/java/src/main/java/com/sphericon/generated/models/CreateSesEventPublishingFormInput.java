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
 * SES&apos;s event-publishing form as a create writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateSesEventPublishingFormInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateSesEventPublishingFormInput} and sets the default values.
     */
    public CreateSesEventPublishingFormInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateSesEventPublishingFormInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateSesEventPublishingFormInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateSesEventPublishingFormInput();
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
        deserializerMap.put("form", (n) -> { this.setForm(n.getEnumValue(CreateSesEventPublishingFormInputForm::forValue)); });
        deserializerMap.put("secret", (n) -> { this.setSecret(n.getStringValue()); });
        deserializerMap.put("user", (n) -> { this.setUser(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the form property value. The form property
     * @return a {@link CreateSesEventPublishingFormInputForm}
     */
    @jakarta.annotation.Nullable
    public CreateSesEventPublishingFormInputForm getForm() {
        return this.backingStore.get("form");
    }
    /**
     * Gets the secret property value. The HTTP basic auth password the sender posts with. Stored encrypted, never returned. On an update blank keeps the saved one while the adapter and form stay the same, and a new one rotates it: the old one stays accepted until it is retired. A create requires it
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSecret() {
        return this.backingStore.get("secret");
    }
    /**
     * Gets the user property value. The HTTP basic auth user name the sender posts with
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getUser() {
        return this.backingStore.get("user");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("form", this.getForm());
        writer.writeStringValue("secret", this.getSecret());
        writer.writeStringValue("user", this.getUser());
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
     * Sets the form property value. The form property
     * @param value Value to set for the form property.
     */
    public void setForm(@jakarta.annotation.Nullable final CreateSesEventPublishingFormInputForm value) {
        this.backingStore.set("form", value);
    }
    /**
     * Sets the secret property value. The HTTP basic auth password the sender posts with. Stored encrypted, never returned. On an update blank keeps the saved one while the adapter and form stay the same, and a new one rotates it: the old one stays accepted until it is retired. A create requires it
     * @param value Value to set for the secret property.
     */
    public void setSecret(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("secret", value);
    }
    /**
     * Sets the user property value. The HTTP basic auth user name the sender posts with
     * @param value Value to set for the user property.
     */
    public void setUser(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("user", value);
    }
}
