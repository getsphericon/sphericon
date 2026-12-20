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
 * Authorize a Provider account and save its first sender in one write. Later senders of the account are added with `POST /integrations`.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateConnectionInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateConnectionInput} and sets the default values.
     */
    public CreateConnectionInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateConnectionInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateConnectionInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateConnectionInput();
    }
    /**
     * Gets the authorization property value. Write-only account settings. Field names come from the installed Provider manifest.
     * @return a {@link ConnectionSettings}
     */
    @jakarta.annotation.Nullable
    public ConnectionSettings getAuthorization() {
        return this.backingStore.get("authorization");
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
        deserializerMap.put("authorization", (n) -> { this.setAuthorization(n.getObjectValue(ConnectionSettings::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("providerId", (n) -> { this.setProviderId(n.getStringValue()); });
        deserializerMap.put("sender", (n) -> { this.setSender(n.getObjectValue(ConnectionFirstSenderInput::createFromDiscriminatorValue)); });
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
     * Gets the providerId property value. The providerId property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getProviderId() {
        return this.backingStore.get("providerId");
    }
    /**
     * Gets the sender property value. The first sender of a new account: a sender whose Connection is the account the request creates.
     * @return a {@link ConnectionFirstSenderInput}
     */
    @jakarta.annotation.Nullable
    public ConnectionFirstSenderInput getSender() {
        return this.backingStore.get("sender");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("authorization", this.getAuthorization());
        writer.writeStringValue("name", this.getName());
        writer.writeStringValue("providerId", this.getProviderId());
        writer.writeObjectValue("sender", this.getSender());
    }
    /**
     * Sets the authorization property value. Write-only account settings. Field names come from the installed Provider manifest.
     * @param value Value to set for the authorization property.
     */
    public void setAuthorization(@jakarta.annotation.Nullable final ConnectionSettings value) {
        this.backingStore.set("authorization", value);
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
     * Sets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the providerId property value. The providerId property
     * @param value Value to set for the providerId property.
     */
    public void setProviderId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("providerId", value);
    }
    /**
     * Sets the sender property value. The first sender of a new account: a sender whose Connection is the account the request creates.
     * @param value Value to set for the sender property.
     */
    public void setSender(@jakarta.annotation.Nullable final ConnectionFirstSenderInput value) {
        this.backingStore.set("sender", value);
    }
}
