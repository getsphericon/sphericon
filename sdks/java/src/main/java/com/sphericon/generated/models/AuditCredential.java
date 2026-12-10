package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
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
     * @return a {@link AuditCredentialClientHost}
     */
    @jakarta.annotation.Nullable
    public AuditCredentialClientHost getClientHost() {
        return this.backingStore.get("clientHost");
    }
    /**
     * Gets the clientName property value. An Agent connection&apos;s client name, as the client declared it when the entry was written; null for any other credential
     * @return a {@link AuditCredentialClientName}
     */
    @jakarta.annotation.Nullable
    public AuditCredentialClientName getClientName() {
        return this.backingStore.get("clientName");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("clientHost", (n) -> { this.setClientHost(n.getObjectValue(AuditCredentialClientHost::createFromDiscriminatorValue)); });
        deserializerMap.put("clientName", (n) -> { this.setClientName(n.getObjectValue(AuditCredentialClientName::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AuditCredentialKind::forValue)); });
        deserializerMap.put("tokenId", (n) -> { this.setTokenId(n.getObjectValue(AuditCredentialTokenId::createFromDiscriminatorValue)); });
        deserializerMap.put("tokenName", (n) -> { this.setTokenName(n.getObjectValue(AuditCredentialTokenName::createFromDiscriminatorValue)); });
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
     * @return a {@link AuditCredentialTokenId}
     */
    @jakarta.annotation.Nullable
    public AuditCredentialTokenId getTokenId() {
        return this.backingStore.get("tokenId");
    }
    /**
     * Gets the tokenName property value. Name snapshot of the token taken when the entry was written; null for a session
     * @return a {@link AuditCredentialTokenName}
     */
    @jakarta.annotation.Nullable
    public AuditCredentialTokenName getTokenName() {
        return this.backingStore.get("tokenName");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("clientHost", this.getClientHost());
        writer.writeObjectValue("clientName", this.getClientName());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("tokenId", this.getTokenId());
        writer.writeObjectValue("tokenName", this.getTokenName());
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
    public void setClientHost(@jakarta.annotation.Nullable final AuditCredentialClientHost value) {
        this.backingStore.set("clientHost", value);
    }
    /**
     * Sets the clientName property value. An Agent connection&apos;s client name, as the client declared it when the entry was written; null for any other credential
     * @param value Value to set for the clientName property.
     */
    public void setClientName(@jakarta.annotation.Nullable final AuditCredentialClientName value) {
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
    public void setTokenId(@jakarta.annotation.Nullable final AuditCredentialTokenId value) {
        this.backingStore.set("tokenId", value);
    }
    /**
     * Sets the tokenName property value. Name snapshot of the token taken when the entry was written; null for a session
     * @param value Value to set for the tokenName property.
     */
    public void setTokenName(@jakarta.annotation.Nullable final AuditCredentialTokenName value) {
        this.backingStore.set("tokenName", value);
    }
    /**
     * Composed type wrapper for classes {@link AuditCredentialClientHostMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditCredentialClientHost implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditCredentialClientHost} and sets the default values.
         */
        public AuditCredentialClientHost() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditCredentialClientHost}
         */
        @jakarta.annotation.Nonnull
        public static AuditCredentialClientHost createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditCredentialClientHost result = new AuditCredentialClientHost();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditCredentialClientHostMember1(new AuditCredentialClientHostMember1());
            }
            return result;
        }
        /**
         * Gets the AuditCredential_clientHostMember1 property value. Composed type representation for type {@link AuditCredentialClientHostMember1}
         * @return a {@link AuditCredentialClientHostMember1}
         */
        @jakarta.annotation.Nullable
        public AuditCredentialClientHostMember1 getAuditCredentialClientHostMember1() {
            return this.backingStore.get("auditCredentialClientHostMember1");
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
            if (this.getAuditCredentialClientHostMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditCredentialClientHostMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getAuditCredentialClientHostMember1());
            }
        }
        /**
         * Sets the AuditCredential_clientHostMember1 property value. Composed type representation for type {@link AuditCredentialClientHostMember1}
         * @param value Value to set for the AuditCredential_clientHostMember1 property.
         */
        public void setAuditCredentialClientHostMember1(@jakarta.annotation.Nullable final AuditCredentialClientHostMember1 value) {
            this.backingStore.set("auditCredentialClientHostMember1", value);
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link AuditCredentialClientNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditCredentialClientName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditCredentialClientName} and sets the default values.
         */
        public AuditCredentialClientName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditCredentialClientName}
         */
        @jakarta.annotation.Nonnull
        public static AuditCredentialClientName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditCredentialClientName result = new AuditCredentialClientName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditCredentialClientNameMember1(new AuditCredentialClientNameMember1());
            }
            return result;
        }
        /**
         * Gets the AuditCredential_clientNameMember1 property value. Composed type representation for type {@link AuditCredentialClientNameMember1}
         * @return a {@link AuditCredentialClientNameMember1}
         */
        @jakarta.annotation.Nullable
        public AuditCredentialClientNameMember1 getAuditCredentialClientNameMember1() {
            return this.backingStore.get("auditCredentialClientNameMember1");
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
            if (this.getAuditCredentialClientNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditCredentialClientNameMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getAuditCredentialClientNameMember1());
            }
        }
        /**
         * Sets the AuditCredential_clientNameMember1 property value. Composed type representation for type {@link AuditCredentialClientNameMember1}
         * @param value Value to set for the AuditCredential_clientNameMember1 property.
         */
        public void setAuditCredentialClientNameMember1(@jakarta.annotation.Nullable final AuditCredentialClientNameMember1 value) {
            this.backingStore.set("auditCredentialClientNameMember1", value);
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link AuditCredentialTokenIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditCredentialTokenId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditCredentialTokenId} and sets the default values.
         */
        public AuditCredentialTokenId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditCredentialTokenId}
         */
        @jakarta.annotation.Nonnull
        public static AuditCredentialTokenId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditCredentialTokenId result = new AuditCredentialTokenId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditCredentialTokenIdMember1(new AuditCredentialTokenIdMember1());
            }
            return result;
        }
        /**
         * Gets the AuditCredential_tokenIdMember1 property value. Composed type representation for type {@link AuditCredentialTokenIdMember1}
         * @return a {@link AuditCredentialTokenIdMember1}
         */
        @jakarta.annotation.Nullable
        public AuditCredentialTokenIdMember1 getAuditCredentialTokenIdMember1() {
            return this.backingStore.get("auditCredentialTokenIdMember1");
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
            if (this.getAuditCredentialTokenIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditCredentialTokenIdMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getAuditCredentialTokenIdMember1());
            }
        }
        /**
         * Sets the AuditCredential_tokenIdMember1 property value. Composed type representation for type {@link AuditCredentialTokenIdMember1}
         * @param value Value to set for the AuditCredential_tokenIdMember1 property.
         */
        public void setAuditCredentialTokenIdMember1(@jakarta.annotation.Nullable final AuditCredentialTokenIdMember1 value) {
            this.backingStore.set("auditCredentialTokenIdMember1", value);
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link AuditCredentialTokenNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditCredentialTokenName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditCredentialTokenName} and sets the default values.
         */
        public AuditCredentialTokenName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditCredentialTokenName}
         */
        @jakarta.annotation.Nonnull
        public static AuditCredentialTokenName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditCredentialTokenName result = new AuditCredentialTokenName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditCredentialTokenNameMember1(new AuditCredentialTokenNameMember1());
            }
            return result;
        }
        /**
         * Gets the AuditCredential_tokenNameMember1 property value. Composed type representation for type {@link AuditCredentialTokenNameMember1}
         * @return a {@link AuditCredentialTokenNameMember1}
         */
        @jakarta.annotation.Nullable
        public AuditCredentialTokenNameMember1 getAuditCredentialTokenNameMember1() {
            return this.backingStore.get("auditCredentialTokenNameMember1");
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
            if (this.getAuditCredentialTokenNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditCredentialTokenNameMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getAuditCredentialTokenNameMember1());
            }
        }
        /**
         * Sets the AuditCredential_tokenNameMember1 property value. Composed type representation for type {@link AuditCredentialTokenNameMember1}
         * @param value Value to set for the AuditCredential_tokenNameMember1 property.
         */
        public void setAuditCredentialTokenNameMember1(@jakarta.annotation.Nullable final AuditCredentialTokenNameMember1 value) {
            this.backingStore.set("auditCredentialTokenNameMember1", value);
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
}
