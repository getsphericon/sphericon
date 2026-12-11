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
 * A Twilio account sending with an API key as a create writes it: its secret is required
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateTwilioApiKeyConfigInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateTwilioApiKeyConfigInput} and sets the default values.
     */
    public CreateTwilioApiKeyConfigInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateTwilioApiKeyConfigInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateTwilioApiKeyConfigInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateTwilioApiKeyConfigInput();
    }
    /**
     * Gets the accountSid property value. The Account SID (`AC`)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAccountSid() {
        return this.backingStore.get("accountSid");
    }
    /**
     * Gets the apiKeySid property value. The API key&apos;s SID (`SK`) to send with
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getApiKeySid() {
        return this.backingStore.get("apiKeySid");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("accountSid", (n) -> { this.setAccountSid(n.getStringValue()); });
        deserializerMap.put("apiKeySid", (n) -> { this.setApiKeySid(n.getStringValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(CreateTwilioApiKeyConfigInputKind::forValue)); });
        deserializerMap.put("secret", (n) -> { this.setSecret(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the from property value. What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG`)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFrom() {
        return this.backingStore.get("from");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link CreateTwilioApiKeyConfigInputKind}
     */
    @jakarta.annotation.Nullable
    public CreateTwilioApiKeyConfigInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the secret property value. The API key&apos;s secret. Write-only: blank on an update keeps the stored one while the Account SID and the API key stay the same, a create requires it
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSecret() {
        return this.backingStore.get("secret");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("accountSid", this.getAccountSid());
        writer.writeStringValue("apiKeySid", this.getApiKeySid());
        writer.writeStringValue("from", this.getFrom());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("secret", this.getSecret());
    }
    /**
     * Sets the accountSid property value. The Account SID (`AC`)
     * @param value Value to set for the accountSid property.
     */
    public void setAccountSid(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("accountSid", value);
    }
    /**
     * Sets the apiKeySid property value. The API key&apos;s SID (`SK`) to send with
     * @param value Value to set for the apiKeySid property.
     */
    public void setApiKeySid(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("apiKeySid", value);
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
     * Sets the from property value. What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG`)
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final CreateTwilioApiKeyConfigInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the secret property value. The API key&apos;s secret. Write-only: blank on an update keeps the stored one while the Account SID and the API key stay the same, a create requires it
     * @param value Value to set for the secret property.
     */
    public void setSecret(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("secret", value);
    }
}
