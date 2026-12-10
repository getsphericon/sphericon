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
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * One immutable Audit entry (Enterprise)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AuditEntryResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AuditEntryResource} and sets the default values.
     */
    public AuditEntryResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AuditEntryResource}
     */
    @jakarta.annotation.Nonnull
    public static AuditEntryResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AuditEntryResource();
    }
    /**
     * Gets the action property value. What was done
     * @return a {@link AuditAction}
     */
    @jakarta.annotation.Nullable
    public AuditAction getAction() {
        return this.backingStore.get("action");
    }
    /**
     * Gets the actor property value. Who did it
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
     * Gets the credential property value. What the actor acted with; null for the system, a staff member and work the server does for a User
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(10);
        deserializerMap.put("action", (n) -> { this.setAction(n.getEnumValue(AuditAction::forValue)); });
        deserializerMap.put("actor", (n) -> { this.setActor(n.getObjectValue(AuditActor::createFromDiscriminatorValue)); });
        deserializerMap.put("credential", (n) -> { this.setCredential(n.getObjectValue(AuditCredential::createFromDiscriminatorValue)); });
        deserializerMap.put("diff", (n) -> { this.setDiff(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("ip", (n) -> { this.setIp(n.getObjectValue(AuditEntryResourceIp::createFromDiscriminatorValue)); });
        deserializerMap.put("occurredAt", (n) -> { this.setOccurredAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("requestId", (n) -> { this.setRequestId(n.getObjectValue(AuditEntryResourceRequestId::createFromDiscriminatorValue)); });
        deserializerMap.put("target", (n) -> { this.setTarget(n.getObjectValue(AuditTarget::createFromDiscriminatorValue)); });
        deserializerMap.put("userAgent", (n) -> { this.setUserAgent(n.getObjectValue(AuditEntryResourceUserAgent::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. Unique identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the ip property value. Client address of the change
     * @return a {@link AuditEntryResourceIp}
     */
    @jakarta.annotation.Nullable
    public AuditEntryResourceIp getIp() {
        return this.backingStore.get("ip");
    }
    /**
     * Gets the occurredAt property value. When the change happened
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getOccurredAt() {
        return this.backingStore.get("occurredAt");
    }
    /**
     * Gets the requestId property value. Request id of the change
     * @return a {@link AuditEntryResourceRequestId}
     */
    @jakarta.annotation.Nullable
    public AuditEntryResourceRequestId getRequestId() {
        return this.backingStore.get("requestId");
    }
    /**
     * Gets the target property value. What it was done to
     * @return a {@link AuditTarget}
     */
    @jakarta.annotation.Nullable
    public AuditTarget getTarget() {
        return this.backingStore.get("target");
    }
    /**
     * Gets the userAgent property value. Client user agent of the change
     * @return a {@link AuditEntryResourceUserAgent}
     */
    @jakarta.annotation.Nullable
    public AuditEntryResourceUserAgent getUserAgent() {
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
        writer.writeStringValue("id", this.getId());
        writer.writeObjectValue("ip", this.getIp());
        writer.writeOffsetDateTimeValue("occurredAt", this.getOccurredAt());
        writer.writeObjectValue("requestId", this.getRequestId());
        writer.writeObjectValue("target", this.getTarget());
        writer.writeObjectValue("userAgent", this.getUserAgent());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the action property value. What was done
     * @param value Value to set for the action property.
     */
    public void setAction(@jakarta.annotation.Nullable final AuditAction value) {
        this.backingStore.set("action", value);
    }
    /**
     * Sets the actor property value. Who did it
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
     * Sets the credential property value. What the actor acted with; null for the system, a staff member and work the server does for a User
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
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the ip property value. Client address of the change
     * @param value Value to set for the ip property.
     */
    public void setIp(@jakarta.annotation.Nullable final AuditEntryResourceIp value) {
        this.backingStore.set("ip", value);
    }
    /**
     * Sets the occurredAt property value. When the change happened
     * @param value Value to set for the occurredAt property.
     */
    public void setOccurredAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("occurredAt", value);
    }
    /**
     * Sets the requestId property value. Request id of the change
     * @param value Value to set for the requestId property.
     */
    public void setRequestId(@jakarta.annotation.Nullable final AuditEntryResourceRequestId value) {
        this.backingStore.set("requestId", value);
    }
    /**
     * Sets the target property value. What it was done to
     * @param value Value to set for the target property.
     */
    public void setTarget(@jakarta.annotation.Nullable final AuditTarget value) {
        this.backingStore.set("target", value);
    }
    /**
     * Sets the userAgent property value. Client user agent of the change
     * @param value Value to set for the userAgent property.
     */
    public void setUserAgent(@jakarta.annotation.Nullable final AuditEntryResourceUserAgent value) {
        this.backingStore.set("userAgent", value);
    }
    /**
     * Composed type wrapper for classes {@link AuditEntryResourceIpMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditEntryResourceIp implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditEntryResourceIp} and sets the default values.
         */
        public AuditEntryResourceIp() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditEntryResourceIp}
         */
        @jakarta.annotation.Nonnull
        public static AuditEntryResourceIp createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditEntryResourceIp result = new AuditEntryResourceIp();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditEntryResourceIpMember1(new AuditEntryResourceIpMember1());
            }
            return result;
        }
        /**
         * Gets the AuditEntryResource_ipMember1 property value. Composed type representation for type {@link AuditEntryResourceIpMember1}
         * @return a {@link AuditEntryResourceIpMember1}
         */
        @jakarta.annotation.Nullable
        public AuditEntryResourceIpMember1 getAuditEntryResourceIpMember1() {
            return this.backingStore.get("auditEntryResourceIpMember1");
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
            if (this.getAuditEntryResourceIpMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditEntryResourceIpMember1());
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
                writer.writeObjectValue(null, this.getAuditEntryResourceIpMember1());
            }
        }
        /**
         * Sets the AuditEntryResource_ipMember1 property value. Composed type representation for type {@link AuditEntryResourceIpMember1}
         * @param value Value to set for the AuditEntryResource_ipMember1 property.
         */
        public void setAuditEntryResourceIpMember1(@jakarta.annotation.Nullable final AuditEntryResourceIpMember1 value) {
            this.backingStore.set("auditEntryResourceIpMember1", value);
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
     * Composed type wrapper for classes {@link AuditEntryResourceRequestIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditEntryResourceRequestId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditEntryResourceRequestId} and sets the default values.
         */
        public AuditEntryResourceRequestId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditEntryResourceRequestId}
         */
        @jakarta.annotation.Nonnull
        public static AuditEntryResourceRequestId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditEntryResourceRequestId result = new AuditEntryResourceRequestId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditEntryResourceRequestIdMember1(new AuditEntryResourceRequestIdMember1());
            }
            return result;
        }
        /**
         * Gets the AuditEntryResource_requestIdMember1 property value. Composed type representation for type {@link AuditEntryResourceRequestIdMember1}
         * @return a {@link AuditEntryResourceRequestIdMember1}
         */
        @jakarta.annotation.Nullable
        public AuditEntryResourceRequestIdMember1 getAuditEntryResourceRequestIdMember1() {
            return this.backingStore.get("auditEntryResourceRequestIdMember1");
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
            if (this.getAuditEntryResourceRequestIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditEntryResourceRequestIdMember1());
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
                writer.writeObjectValue(null, this.getAuditEntryResourceRequestIdMember1());
            }
        }
        /**
         * Sets the AuditEntryResource_requestIdMember1 property value. Composed type representation for type {@link AuditEntryResourceRequestIdMember1}
         * @param value Value to set for the AuditEntryResource_requestIdMember1 property.
         */
        public void setAuditEntryResourceRequestIdMember1(@jakarta.annotation.Nullable final AuditEntryResourceRequestIdMember1 value) {
            this.backingStore.set("auditEntryResourceRequestIdMember1", value);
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
     * Composed type wrapper for classes {@link AuditEntryResourceUserAgentMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditEntryResourceUserAgent implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditEntryResourceUserAgent} and sets the default values.
         */
        public AuditEntryResourceUserAgent() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditEntryResourceUserAgent}
         */
        @jakarta.annotation.Nonnull
        public static AuditEntryResourceUserAgent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditEntryResourceUserAgent result = new AuditEntryResourceUserAgent();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditEntryResourceUserAgentMember1(new AuditEntryResourceUserAgentMember1());
            }
            return result;
        }
        /**
         * Gets the AuditEntryResource_userAgentMember1 property value. Composed type representation for type {@link AuditEntryResourceUserAgentMember1}
         * @return a {@link AuditEntryResourceUserAgentMember1}
         */
        @jakarta.annotation.Nullable
        public AuditEntryResourceUserAgentMember1 getAuditEntryResourceUserAgentMember1() {
            return this.backingStore.get("auditEntryResourceUserAgentMember1");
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
            if (this.getAuditEntryResourceUserAgentMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditEntryResourceUserAgentMember1());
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
                writer.writeObjectValue(null, this.getAuditEntryResourceUserAgentMember1());
            }
        }
        /**
         * Sets the AuditEntryResource_userAgentMember1 property value. Composed type representation for type {@link AuditEntryResourceUserAgentMember1}
         * @param value Value to set for the AuditEntryResource_userAgentMember1 property.
         */
        public void setAuditEntryResourceUserAgentMember1(@jakarta.annotation.Nullable final AuditEntryResourceUserAgentMember1 value) {
            this.backingStore.set("auditEntryResourceUserAgentMember1", value);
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
