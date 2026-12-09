package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Who wrote a change to an authored object (ADR 0132)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class Author implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link Author} and sets the default values.
     */
    public Author() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link Author}
     */
    @jakarta.annotation.Nonnull
    public static Author createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new Author();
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
     * Gets the client property value. The client of an Agent connection; absent for any other kind
     * @return a {@link AuthorClient}
     */
    @jakarta.annotation.Nullable
    public AuthorClient getClient() {
        return this.backingStore.get("client");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("client", (n) -> { this.setClient(n.getObjectValue(AuthorClient::createFromDiscriminatorValue)); });
        deserializerMap.put("firstWriteAt", (n) -> { this.setFirstWriteAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AuthorKind::forValue)); });
        deserializerMap.put("lastWriteAt", (n) -> { this.setLastWriteAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("token", (n) -> { this.setToken(n.getObjectValue(AuthorToken::createFromDiscriminatorValue)); });
        deserializerMap.put("user", (n) -> { this.setUser(n.getObjectValue(AuthorUser::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the firstWriteAt property value. The author&apos;s first write since the object was last approved, or since it was made for an object never approved (a segment, a template)
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getFirstWriteAt() {
        return this.backingStore.get("firstWriteAt");
    }
    /**
     * Gets the kind property value. What wrote it
     * @return a {@link AuthorKind}
     */
    @jakarta.annotation.Nullable
    public AuthorKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the lastWriteAt property value. The author&apos;s last write
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getLastWriteAt() {
        return this.backingStore.get("lastWriteAt");
    }
    /**
     * Gets the token property value. The token: absent for a User in the app
     * @return a {@link AuthorToken}
     */
    @jakarta.annotation.Nullable
    public AuthorToken getToken() {
        return this.backingStore.get("token");
    }
    /**
     * Gets the user property value. The User: a User in the app, the User of a Personal token or of an Agent connection; absent for the Workspace&apos;s API token
     * @return a {@link AuthorUser}
     */
    @jakarta.annotation.Nullable
    public AuthorUser getUser() {
        return this.backingStore.get("user");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("client", this.getClient());
        writer.writeOffsetDateTimeValue("firstWriteAt", this.getFirstWriteAt());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeOffsetDateTimeValue("lastWriteAt", this.getLastWriteAt());
        writer.writeObjectValue("token", this.getToken());
        writer.writeObjectValue("user", this.getUser());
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
     * Sets the client property value. The client of an Agent connection; absent for any other kind
     * @param value Value to set for the client property.
     */
    public void setClient(@jakarta.annotation.Nullable final AuthorClient value) {
        this.backingStore.set("client", value);
    }
    /**
     * Sets the firstWriteAt property value. The author&apos;s first write since the object was last approved, or since it was made for an object never approved (a segment, a template)
     * @param value Value to set for the firstWriteAt property.
     */
    public void setFirstWriteAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("firstWriteAt", value);
    }
    /**
     * Sets the kind property value. What wrote it
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final AuthorKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the lastWriteAt property value. The author&apos;s last write
     * @param value Value to set for the lastWriteAt property.
     */
    public void setLastWriteAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("lastWriteAt", value);
    }
    /**
     * Sets the token property value. The token: absent for a User in the app
     * @param value Value to set for the token property.
     */
    public void setToken(@jakarta.annotation.Nullable final AuthorToken value) {
        this.backingStore.set("token", value);
    }
    /**
     * Sets the user property value. The User: a User in the app, the User of a Personal token or of an Agent connection; absent for the Workspace&apos;s API token
     * @param value Value to set for the user property.
     */
    public void setUser(@jakarta.annotation.Nullable final AuthorUser value) {
        this.backingStore.set("user", value);
    }
}
