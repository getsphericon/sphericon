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
 * The data of `audit.entry`: the entry as the Audit log shows it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AuditEntryWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AuditEntryWebhookData} and sets the default values.
     */
    public AuditEntryWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AuditEntryWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static AuditEntryWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AuditEntryWebhookData();
    }
    /**
     * Gets the action property value. What an Audit entry says was done, as `&lt;entity&gt;.&lt;verb&gt;`: an action the server records on itsown, or the create, update or delete of an audited object
     * @return a {@link AuditAction}
     */
    @jakarta.annotation.Nullable
    public AuditAction getAction() {
        return this.backingStore.get("action");
    }
    /**
     * Gets the actor property value. The actor of an Audit entry
     * @return a {@link AuditActor}
     */
    @jakarta.annotation.Nullable
    public AuditActor getActor() {
        return this.backingStore.get("actor");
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
     * Gets the credential property value. What the actor acted with; null for the system and a staff member
     * @return a {@link AuditCredential}
     */
    @jakarta.annotation.Nullable
    public AuditCredential getCredential() {
        return this.backingStore.get("credential");
    }
    /**
     * Gets the diff property value. Before/after of the changed fields; secrets appear as changed only
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getDiff() {
        return this.backingStore.get("diff");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("action", (n) -> { this.setAction(n.getEnumValue(AuditAction::forValue)); });
        deserializerMap.put("actor", (n) -> { this.setActor(n.getObjectValue(AuditActor::createFromDiscriminatorValue)); });
        deserializerMap.put("credential", (n) -> { this.setCredential(n.getObjectValue(AuditCredential::createFromDiscriminatorValue)); });
        deserializerMap.put("diff", (n) -> { this.setDiff(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("ip", (n) -> { this.setIp(n.getObjectValue(AuditEntryWebhookDataIp::createFromDiscriminatorValue)); });
        deserializerMap.put("requestId", (n) -> { this.setRequestId(n.getObjectValue(AuditEntryWebhookDataRequestId::createFromDiscriminatorValue)); });
        deserializerMap.put("target", (n) -> { this.setTarget(n.getObjectValue(AuditTarget::createFromDiscriminatorValue)); });
        deserializerMap.put("userAgent", (n) -> { this.setUserAgent(n.getObjectValue(AuditEntryWebhookDataUserAgent::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the ip property value. The ip property
     * @return a {@link AuditEntryWebhookDataIp}
     */
    @jakarta.annotation.Nullable
    public AuditEntryWebhookDataIp getIp() {
        return this.backingStore.get("ip");
    }
    /**
     * Gets the requestId property value. The requestId property
     * @return a {@link AuditEntryWebhookDataRequestId}
     */
    @jakarta.annotation.Nullable
    public AuditEntryWebhookDataRequestId getRequestId() {
        return this.backingStore.get("requestId");
    }
    /**
     * Gets the target property value. What an audited change was done to
     * @return a {@link AuditTarget}
     */
    @jakarta.annotation.Nullable
    public AuditTarget getTarget() {
        return this.backingStore.get("target");
    }
    /**
     * Gets the userAgent property value. The userAgent property
     * @return a {@link AuditEntryWebhookDataUserAgent}
     */
    @jakarta.annotation.Nullable
    public AuditEntryWebhookDataUserAgent getUserAgent() {
        return this.backingStore.get("userAgent");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("action", this.getAction());
        writer.writeObjectValue("actor", this.getActor());
        writer.writeObjectValue("credential", this.getCredential());
        writer.writeObjectValue("diff", this.getDiff());
        writer.writeObjectValue("ip", this.getIp());
        writer.writeObjectValue("requestId", this.getRequestId());
        writer.writeObjectValue("target", this.getTarget());
        writer.writeObjectValue("userAgent", this.getUserAgent());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the action property value. What an Audit entry says was done, as `&lt;entity&gt;.&lt;verb&gt;`: an action the server records on itsown, or the create, update or delete of an audited object
     * @param value Value to set for the action property.
     */
    public void setAction(@jakarta.annotation.Nullable final AuditAction value) {
        this.backingStore.set("action", value);
    }
    /**
     * Sets the actor property value. The actor of an Audit entry
     * @param value Value to set for the actor property.
     */
    public void setActor(@jakarta.annotation.Nullable final AuditActor value) {
        this.backingStore.set("actor", value);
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
     * Sets the credential property value. What the actor acted with; null for the system and a staff member
     * @param value Value to set for the credential property.
     */
    public void setCredential(@jakarta.annotation.Nullable final AuditCredential value) {
        this.backingStore.set("credential", value);
    }
    /**
     * Sets the diff property value. Before/after of the changed fields; secrets appear as changed only
     * @param value Value to set for the diff property.
     */
    public void setDiff(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("diff", value);
    }
    /**
     * Sets the ip property value. The ip property
     * @param value Value to set for the ip property.
     */
    public void setIp(@jakarta.annotation.Nullable final AuditEntryWebhookDataIp value) {
        this.backingStore.set("ip", value);
    }
    /**
     * Sets the requestId property value. The requestId property
     * @param value Value to set for the requestId property.
     */
    public void setRequestId(@jakarta.annotation.Nullable final AuditEntryWebhookDataRequestId value) {
        this.backingStore.set("requestId", value);
    }
    /**
     * Sets the target property value. What an audited change was done to
     * @param value Value to set for the target property.
     */
    public void setTarget(@jakarta.annotation.Nullable final AuditTarget value) {
        this.backingStore.set("target", value);
    }
    /**
     * Sets the userAgent property value. The userAgent property
     * @param value Value to set for the userAgent property.
     */
    public void setUserAgent(@jakarta.annotation.Nullable final AuditEntryWebhookDataUserAgent value) {
        this.backingStore.set("userAgent", value);
    }
    /**
     * Composed type wrapper for classes {@link AuditEntryWebhookDataIpMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditEntryWebhookDataIp implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditEntryWebhookDataIp} and sets the default values.
         */
        public AuditEntryWebhookDataIp() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditEntryWebhookDataIp}
         */
        @jakarta.annotation.Nonnull
        public static AuditEntryWebhookDataIp createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditEntryWebhookDataIp result = new AuditEntryWebhookDataIp();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditEntryWebhookDataIpMember1(new AuditEntryWebhookDataIpMember1());
            }
            return result;
        }
        /**
         * Gets the AuditEntryWebhookData_ipMember1 property value. Composed type representation for type {@link AuditEntryWebhookDataIpMember1}
         * @return a {@link AuditEntryWebhookDataIpMember1}
         */
        @jakarta.annotation.Nullable
        public AuditEntryWebhookDataIpMember1 getAuditEntryWebhookDataIpMember1() {
            return this.backingStore.get("auditEntryWebhookDataIpMember1");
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
            if (this.getAuditEntryWebhookDataIpMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditEntryWebhookDataIpMember1());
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
                writer.writeObjectValue(null, this.getAuditEntryWebhookDataIpMember1());
            }
        }
        /**
         * Sets the AuditEntryWebhookData_ipMember1 property value. Composed type representation for type {@link AuditEntryWebhookDataIpMember1}
         * @param value Value to set for the AuditEntryWebhookData_ipMember1 property.
         */
        public void setAuditEntryWebhookDataIpMember1(@jakarta.annotation.Nullable final AuditEntryWebhookDataIpMember1 value) {
            this.backingStore.set("auditEntryWebhookDataIpMember1", value);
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
     * Composed type wrapper for classes {@link AuditEntryWebhookDataRequestIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditEntryWebhookDataRequestId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditEntryWebhookDataRequestId} and sets the default values.
         */
        public AuditEntryWebhookDataRequestId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditEntryWebhookDataRequestId}
         */
        @jakarta.annotation.Nonnull
        public static AuditEntryWebhookDataRequestId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditEntryWebhookDataRequestId result = new AuditEntryWebhookDataRequestId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditEntryWebhookDataRequestIdMember1(new AuditEntryWebhookDataRequestIdMember1());
            }
            return result;
        }
        /**
         * Gets the AuditEntryWebhookData_requestIdMember1 property value. Composed type representation for type {@link AuditEntryWebhookDataRequestIdMember1}
         * @return a {@link AuditEntryWebhookDataRequestIdMember1}
         */
        @jakarta.annotation.Nullable
        public AuditEntryWebhookDataRequestIdMember1 getAuditEntryWebhookDataRequestIdMember1() {
            return this.backingStore.get("auditEntryWebhookDataRequestIdMember1");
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
            if (this.getAuditEntryWebhookDataRequestIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditEntryWebhookDataRequestIdMember1());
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
                writer.writeObjectValue(null, this.getAuditEntryWebhookDataRequestIdMember1());
            }
        }
        /**
         * Sets the AuditEntryWebhookData_requestIdMember1 property value. Composed type representation for type {@link AuditEntryWebhookDataRequestIdMember1}
         * @param value Value to set for the AuditEntryWebhookData_requestIdMember1 property.
         */
        public void setAuditEntryWebhookDataRequestIdMember1(@jakarta.annotation.Nullable final AuditEntryWebhookDataRequestIdMember1 value) {
            this.backingStore.set("auditEntryWebhookDataRequestIdMember1", value);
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
     * Composed type wrapper for classes {@link AuditEntryWebhookDataUserAgentMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditEntryWebhookDataUserAgent implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditEntryWebhookDataUserAgent} and sets the default values.
         */
        public AuditEntryWebhookDataUserAgent() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditEntryWebhookDataUserAgent}
         */
        @jakarta.annotation.Nonnull
        public static AuditEntryWebhookDataUserAgent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditEntryWebhookDataUserAgent result = new AuditEntryWebhookDataUserAgent();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditEntryWebhookDataUserAgentMember1(new AuditEntryWebhookDataUserAgentMember1());
            }
            return result;
        }
        /**
         * Gets the AuditEntryWebhookData_userAgentMember1 property value. Composed type representation for type {@link AuditEntryWebhookDataUserAgentMember1}
         * @return a {@link AuditEntryWebhookDataUserAgentMember1}
         */
        @jakarta.annotation.Nullable
        public AuditEntryWebhookDataUserAgentMember1 getAuditEntryWebhookDataUserAgentMember1() {
            return this.backingStore.get("auditEntryWebhookDataUserAgentMember1");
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
            if (this.getAuditEntryWebhookDataUserAgentMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditEntryWebhookDataUserAgentMember1());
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
                writer.writeObjectValue(null, this.getAuditEntryWebhookDataUserAgentMember1());
            }
        }
        /**
         * Sets the AuditEntryWebhookData_userAgentMember1 property value. Composed type representation for type {@link AuditEntryWebhookDataUserAgentMember1}
         * @param value Value to set for the AuditEntryWebhookData_userAgentMember1 property.
         */
        public void setAuditEntryWebhookDataUserAgentMember1(@jakarta.annotation.Nullable final AuditEntryWebhookDataUserAgentMember1 value) {
            this.backingStore.set("auditEntryWebhookDataUserAgentMember1", value);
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
