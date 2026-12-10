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
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ApiTokenInfo implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ApiTokenInfo} and sets the default values.
     */
    public ApiTokenInfo() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ApiTokenInfo}
     */
    @jakarta.annotation.Nonnull
    public static ApiTokenInfo createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ApiTokenInfo();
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
     * Gets the apiVersion property value. The version of the API the token was created at and pins (ADR 0222): a request that sends no`Sphericon-Version` is answered at it
     * @return a {@link ApiVersion}
     */
    @jakarta.annotation.Nullable
    public ApiVersion getApiVersion() {
        return this.backingStore.get("apiVersion");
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
     * Gets the createdAt property value. The createdAt property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(9);
        deserializerMap.put("apiVersion", (n) -> { this.setApiVersion(n.getEnumValue(ApiVersion::forValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("expiresAt", (n) -> { this.setExpiresAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("lastUsedAt", (n) -> { this.setLastUsedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("revokedAt", (n) -> { this.setRevokedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("scopes", (n) -> { this.setScopes(n.getCollectionOfEnumValues(ApiTokenScope::forValue)); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The formatmakes the Go servers parse it into an int64: a malformed id is refused as a 400 beforea handler runs. The pattern says the same in the contract, so a client (or a fuzzer) cantell a malformed id from a valid one without trying it: a key is positive and writtenwithout leading zeros, and eighteen digits is the most it reaches, so every id the schemaadmits fits an int64.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the lastUsedAt property value. The lastUsedAt property
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getLastUsedAt() {
        return this.backingStore.get("lastUsedAt");
    }
    /**
     * Gets the name property value. The name property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the revokedAt property value. The revokedAt property
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getRevokedAt() {
        return this.backingStore.get("revokedAt");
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
     * Gets the updatedAt property value. The updatedAt property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getUpdatedAt() {
        return this.backingStore.get("updatedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("apiVersion", this.getApiVersion());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("expiresAt", this.getExpiresAt());
        writer.writeStringValue("id", this.getId());
        writer.writeObjectValue("lastUsedAt", this.getLastUsedAt());
        writer.writeStringValue("name", this.getName());
        writer.writeObjectValue("revokedAt", this.getRevokedAt());
        writer.writeCollectionOfEnumValues("scopes", this.getScopes());
        writer.writeOffsetDateTimeValue("updatedAt", this.getUpdatedAt());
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
     * Sets the apiVersion property value. The version of the API the token was created at and pins (ADR 0222): a request that sends no`Sphericon-Version` is answered at it
     * @param value Value to set for the apiVersion property.
     */
    public void setApiVersion(@jakarta.annotation.Nullable final ApiVersion value) {
        this.backingStore.set("apiVersion", value);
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
     * Sets the createdAt property value. The createdAt property
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the expiresAt property value. The expiresAt property
     * @param value Value to set for the expiresAt property.
     */
    public void setExpiresAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("expiresAt", value);
    }
    /**
     * Sets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The formatmakes the Go servers parse it into an int64: a malformed id is refused as a 400 beforea handler runs. The pattern says the same in the contract, so a client (or a fuzzer) cantell a malformed id from a valid one without trying it: a key is positive and writtenwithout leading zeros, and eighteen digits is the most it reaches, so every id the schemaadmits fits an int64.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the lastUsedAt property value. The lastUsedAt property
     * @param value Value to set for the lastUsedAt property.
     */
    public void setLastUsedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("lastUsedAt", value);
    }
    /**
     * Sets the name property value. The name property
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the revokedAt property value. The revokedAt property
     * @param value Value to set for the revokedAt property.
     */
    public void setRevokedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("revokedAt", value);
    }
    /**
     * Sets the scopes property value. The scopes property
     * @param value Value to set for the scopes property.
     */
    public void setScopes(@jakarta.annotation.Nullable final java.util.List<ApiTokenScope> value) {
        this.backingStore.set("scopes", value);
    }
    /**
     * Sets the updatedAt property value. The updatedAt property
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
}
