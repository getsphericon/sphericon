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
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateApiTokenInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateApiTokenInput} and sets the default values.
     */
    public CreateApiTokenInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateApiTokenInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateApiTokenInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateApiTokenInput();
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
     * Gets the expiresAt property value. The expiresAt property
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getExpiresAt() {
        return this.backingStore.get("expiresAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("expiresAt", (n) -> { this.setExpiresAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("scopes", (n) -> { this.setScopes(n.getCollectionOfEnumValues(ApiTokenScope::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the scopes property value. The scopes property
     * @return a {@link java.util.List<ApiTokenScope>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ApiTokenScope> getScopes() {
        return this.backingStore.get("scopes");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("expiresAt", this.getExpiresAt());
        writer.writeStringValue("name", this.getName());
        writer.writeCollectionOfEnumValues("scopes", this.getScopes());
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
     * Sets the expiresAt property value. The expiresAt property
     * @param value Value to set for the expiresAt property.
     */
    public void setExpiresAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("expiresAt", value);
    }
    /**
     * Sets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the scopes property value. The scopes property
     * @param value Value to set for the scopes property.
     */
    public void setScopes(@jakarta.annotation.Nullable final java.util.List<ApiTokenScope> value) {
        this.backingStore.set("scopes", value);
    }
}
