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
 * The actor of an Audit entry
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AuditActor implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AuditActor} and sets the default values.
     */
    public AuditActor() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AuditActor}
     */
    @jakarta.annotation.Nonnull
    public static AuditActor createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AuditActor();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("id", (n) -> { this.setId(n.getObjectValue(AuditActorId::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AuditActorKind::forValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getObjectValue(AuditActorName::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The actor&apos;s id (a User id or an API token id); null for the system
     * @return a {@link AuditActorId}
     */
    @jakarta.annotation.Nullable
    public AuditActorId getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the kind property value. The kind of actor; a staff member is shown to the customer as &quot;Sphericon staff&quot;
     * @return a {@link AuditActorKind}
     */
    @jakarta.annotation.Nullable
    public AuditActorKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the name property value. Display name snapshot taken when the entry was written
     * @return a {@link AuditActorName}
     */
    @jakarta.annotation.Nullable
    public AuditActorName getName() {
        return this.backingStore.get("name");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("id", this.getId());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("name", this.getName());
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
     * Sets the id property value. The actor&apos;s id (a User id or an API token id); null for the system
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final AuditActorId value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the kind property value. The kind of actor; a staff member is shown to the customer as &quot;Sphericon staff&quot;
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final AuditActorKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the name property value. Display name snapshot taken when the entry was written
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final AuditActorName value) {
        this.backingStore.set("name", value);
    }
    /**
     * Composed type wrapper for classes {@link AuditActorIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditActorId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditActorId} and sets the default values.
         */
        public AuditActorId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditActorId}
         */
        @jakarta.annotation.Nonnull
        public static AuditActorId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditActorId result = new AuditActorId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditActorIdMember1(new AuditActorIdMember1());
            }
            return result;
        }
        /**
         * Gets the AuditActor_idMember1 property value. Composed type representation for type {@link AuditActorIdMember1}
         * @return a {@link AuditActorIdMember1}
         */
        @jakarta.annotation.Nullable
        public AuditActorIdMember1 getAuditActorIdMember1() {
            return this.backingStore.get("auditActorIdMember1");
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
            if (this.getAuditActorIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditActorIdMember1());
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
                writer.writeObjectValue(null, this.getAuditActorIdMember1());
            }
        }
        /**
         * Sets the AuditActor_idMember1 property value. Composed type representation for type {@link AuditActorIdMember1}
         * @param value Value to set for the AuditActor_idMember1 property.
         */
        public void setAuditActorIdMember1(@jakarta.annotation.Nullable final AuditActorIdMember1 value) {
            this.backingStore.set("auditActorIdMember1", value);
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
     * Composed type wrapper for classes {@link AuditActorNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AuditActorName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AuditActorName} and sets the default values.
         */
        public AuditActorName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AuditActorName}
         */
        @jakarta.annotation.Nonnull
        public static AuditActorName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AuditActorName result = new AuditActorName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAuditActorNameMember1(new AuditActorNameMember1());
            }
            return result;
        }
        /**
         * Gets the AuditActor_nameMember1 property value. Composed type representation for type {@link AuditActorNameMember1}
         * @return a {@link AuditActorNameMember1}
         */
        @jakarta.annotation.Nullable
        public AuditActorNameMember1 getAuditActorNameMember1() {
            return this.backingStore.get("auditActorNameMember1");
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
            if (this.getAuditActorNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAuditActorNameMember1());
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
                writer.writeObjectValue(null, this.getAuditActorNameMember1());
            }
        }
        /**
         * Sets the AuditActor_nameMember1 property value. Composed type representation for type {@link AuditActorNameMember1}
         * @param value Value to set for the AuditActor_nameMember1 property.
         */
        public void setAuditActorNameMember1(@jakarta.annotation.Nullable final AuditActorNameMember1 value) {
            this.backingStore.set("auditActorNameMember1", value);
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
