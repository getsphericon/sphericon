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
 * SES&apos;s event-publishing form as saved
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SesEventPublishingFormResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SesEventPublishingFormResource} and sets the default values.
     */
    public SesEventPublishingFormResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SesEventPublishingFormResource}
     */
    @jakarta.annotation.Nonnull
    public static SesEventPublishingFormResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SesEventPublishingFormResource();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("form", (n) -> { this.setForm(n.getEnumValue(SesEventPublishingFormResourceForm::forValue)); });
        deserializerMap.put("secretsRetiring", (n) -> { this.setSecretsRetiring(n.getCollectionOfEnumValues(SesEventPublishingSecret::forValue)); });
        deserializerMap.put("secretsSet", (n) -> { this.setSecretsSet(n.getCollectionOfEnumValues(SesEventPublishingSecret::forValue)); });
        deserializerMap.put("user", (n) -> { this.setUser(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the form property value. The form property
     * @return a {@link SesEventPublishingFormResourceForm}
     */
    @jakarta.annotation.Nullable
    public SesEventPublishingFormResourceForm getForm() {
        return this.backingStore.get("form");
    }
    /**
     * Gets the secretsRetiring property value. The secret settings that are rotating: a retiring value is still accepted beside the current one
     * @return a {@link java.util.List<SesEventPublishingSecret>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<SesEventPublishingSecret> getSecretsRetiring() {
        return this.backingStore.get("secretsRetiring");
    }
    /**
     * Gets the secretsSet property value. The secret settings that have a stored value, which no read shows
     * @return a {@link java.util.List<SesEventPublishingSecret>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<SesEventPublishingSecret> getSecretsSet() {
        return this.backingStore.get("secretsSet");
    }
    /**
     * Gets the user property value. The HTTP basic auth user name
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
        writer.writeCollectionOfEnumValues("secretsRetiring", this.getSecretsRetiring());
        writer.writeCollectionOfEnumValues("secretsSet", this.getSecretsSet());
        writer.writeStringValue("user", this.getUser());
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
     * Sets the form property value. The form property
     * @param value Value to set for the form property.
     */
    public void setForm(@jakarta.annotation.Nullable final SesEventPublishingFormResourceForm value) {
        this.backingStore.set("form", value);
    }
    /**
     * Sets the secretsRetiring property value. The secret settings that are rotating: a retiring value is still accepted beside the current one
     * @param value Value to set for the secretsRetiring property.
     */
    public void setSecretsRetiring(@jakarta.annotation.Nullable final java.util.List<SesEventPublishingSecret> value) {
        this.backingStore.set("secretsRetiring", value);
    }
    /**
     * Sets the secretsSet property value. The secret settings that have a stored value, which no read shows
     * @param value Value to set for the secretsSet property.
     */
    public void setSecretsSet(@jakarta.annotation.Nullable final java.util.List<SesEventPublishingSecret> value) {
        this.backingStore.set("secretsSet", value);
    }
    /**
     * Sets the user property value. The HTTP basic auth user name
     * @param value Value to set for the user property.
     */
    public void setUser(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("user", value);
    }
}
