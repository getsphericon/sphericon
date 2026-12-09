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
 * The credential an audited change was made with, which tells an agent from a person
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AuditCredential implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AuditCredential} and sets the default values.
     */
    public AuditCredential() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AuditCredential}
     */
    @jakarta.annotation.Nonnull
    public static AuditCredential createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AuditCredential();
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
     * Gets the clientHost property value. The host of an Agent connection client&apos;s id, known only when that id is the URL of a Client ID Metadata Document; null for a dynamically registered client and any other credential
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getClientHost() {
        return this.backingStore.get("clientHost");
    }
    /**
     * Gets the clientName property value. An Agent connection&apos;s client name, as the client declared it when the entry was written; null for any other credential
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getClientName() {
        return this.backingStore.get("clientName");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("clientHost", (n) -> { this.setClientHost(n.getStringValue()); });
        deserializerMap.put("clientName", (n) -> { this.setClientName(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AuditCredentialKind::forValue)); });
        deserializerMap.put("tokenId", (n) -> { this.setTokenId(n.getStringValue()); });
        deserializerMap.put("tokenName", (n) -> { this.setTokenName(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. What the actor acted with; a Personal token and an Agent connection act as their User
     * @return a {@link AuditCredentialKind}
     */
    @jakarta.annotation.Nullable
    public AuditCredentialKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the tokenId property value. The token&apos;s id; null for a session
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTokenId() {
        return this.backingStore.get("tokenId");
    }
    /**
     * Gets the tokenName property value. Name snapshot of the token taken when the entry was written; null for a session
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTokenName() {
        return this.backingStore.get("tokenName");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("clientHost", this.getClientHost());
        writer.writeStringValue("clientName", this.getClientName());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("tokenId", this.getTokenId());
        writer.writeStringValue("tokenName", this.getTokenName());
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
     * Sets the clientHost property value. The host of an Agent connection client&apos;s id, known only when that id is the URL of a Client ID Metadata Document; null for a dynamically registered client and any other credential
     * @param value Value to set for the clientHost property.
     */
    public void setClientHost(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("clientHost", value);
    }
    /**
     * Sets the clientName property value. An Agent connection&apos;s client name, as the client declared it when the entry was written; null for any other credential
     * @param value Value to set for the clientName property.
     */
    public void setClientName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("clientName", value);
    }
    /**
     * Sets the kind property value. What the actor acted with; a Personal token and an Agent connection act as their User
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final AuditCredentialKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the tokenId property value. The token&apos;s id; null for a session
     * @param value Value to set for the tokenId property.
     */
    public void setTokenId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("tokenId", value);
    }
    /**
     * Sets the tokenName property value. Name snapshot of the token taken when the entry was written; null for a session
     * @param value Value to set for the tokenName property.
     */
    public void setTokenName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("tokenName", value);
    }
}
