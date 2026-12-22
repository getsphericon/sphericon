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
 * The data of `contact.erased` (ADR 0021): the person&apos;s keys, so the receiver erases its own copies
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ContactErasedWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ContactErasedWebhookData} and sets the default values.
     */
    public ContactErasedWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ContactErasedWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static ContactErasedWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ContactErasedWebhookData();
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
     * Gets the contactId property value. The erased Contact&apos;s id, which points at nothing any more; null when no Contact matched
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the emailHash property value. SHA-256 (hex) of the lowercased email address; null when there was none
     * @return a {@link ContactErasedWebhookDataEmailHash}
     */
    @jakarta.annotation.Nullable
    public ContactErasedWebhookDataEmailHash getEmailHash() {
        return this.backingStore.get("emailHash");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("emailHash", (n) -> { this.setEmailHash(n.getObjectValue(ContactErasedWebhookDataEmailHash::createFromDiscriminatorValue)); });
        deserializerMap.put("identifierKind", (n) -> { this.setIdentifierKind(n.getEnumValue(ErasureIdentifierKind::forValue)); });
        deserializerMap.put("phoneHash", (n) -> { this.setPhoneHash(n.getObjectValue(ContactErasedWebhookDataPhoneHash::createFromDiscriminatorValue)); });
        deserializerMap.put("requesterId", (n) -> { this.setRequesterId(n.getStringValue()); });
        deserializerMap.put("requesterKind", (n) -> { this.setRequesterKind(n.getEnumValue(ErasureRequesterKind::forValue)); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getStringValue()); });
        deserializerMap.put("visitors", (n) -> { this.setVisitors(n.getCollectionOfObjectValues(ErasedVisitor::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the identifierKind property value. What the request named the person by
     * @return a {@link ErasureIdentifierKind}
     */
    @jakarta.annotation.Nullable
    public ErasureIdentifierKind getIdentifierKind() {
        return this.backingStore.get("identifierKind");
    }
    /**
     * Gets the phoneHash property value. SHA-256 (hex) of the phone number; null when there was none
     * @return a {@link ContactErasedWebhookDataPhoneHash}
     */
    @jakarta.annotation.Nullable
    public ContactErasedWebhookDataPhoneHash getPhoneHash() {
        return this.backingStore.get("phoneHash");
    }
    /**
     * Gets the requesterId property value. The User or API token that requested it
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getRequesterId() {
        return this.backingStore.get("requesterId");
    }
    /**
     * Gets the requesterKind property value. Who requested the Erasure
     * @return a {@link ErasureRequesterKind}
     */
    @jakarta.annotation.Nullable
    public ErasureRequesterKind getRequesterKind() {
        return this.backingStore.get("requesterKind");
    }
    /**
     * Gets the subjectId property value. The erased Contact&apos;s subject id, or its id when it had none
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSubjectId() {
        return this.backingStore.get("subjectId");
    }
    /**
     * Gets the visitors property value. The anonymous devices erased with the person, each with the namespace its id is in
     * @return a {@link java.util.List<ErasedVisitor>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ErasedVisitor> getVisitors() {
        return this.backingStore.get("visitors");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("contactId", this.getContactId());
        writer.writeObjectValue("emailHash", this.getEmailHash());
        writer.writeEnumValue("identifierKind", this.getIdentifierKind());
        writer.writeObjectValue("phoneHash", this.getPhoneHash());
        writer.writeStringValue("requesterId", this.getRequesterId());
        writer.writeEnumValue("requesterKind", this.getRequesterKind());
        writer.writeStringValue("subjectId", this.getSubjectId());
        writer.writeCollectionOfObjectValues("visitors", this.getVisitors());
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
     * Sets the contactId property value. The erased Contact&apos;s id, which points at nothing any more; null when no Contact matched
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the emailHash property value. SHA-256 (hex) of the lowercased email address; null when there was none
     * @param value Value to set for the emailHash property.
     */
    public void setEmailHash(@jakarta.annotation.Nullable final ContactErasedWebhookDataEmailHash value) {
        this.backingStore.set("emailHash", value);
    }
    /**
     * Sets the identifierKind property value. What the request named the person by
     * @param value Value to set for the identifierKind property.
     */
    public void setIdentifierKind(@jakarta.annotation.Nullable final ErasureIdentifierKind value) {
        this.backingStore.set("identifierKind", value);
    }
    /**
     * Sets the phoneHash property value. SHA-256 (hex) of the phone number; null when there was none
     * @param value Value to set for the phoneHash property.
     */
    public void setPhoneHash(@jakarta.annotation.Nullable final ContactErasedWebhookDataPhoneHash value) {
        this.backingStore.set("phoneHash", value);
    }
    /**
     * Sets the requesterId property value. The User or API token that requested it
     * @param value Value to set for the requesterId property.
     */
    public void setRequesterId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("requesterId", value);
    }
    /**
     * Sets the requesterKind property value. Who requested the Erasure
     * @param value Value to set for the requesterKind property.
     */
    public void setRequesterKind(@jakarta.annotation.Nullable final ErasureRequesterKind value) {
        this.backingStore.set("requesterKind", value);
    }
    /**
     * Sets the subjectId property value. The erased Contact&apos;s subject id, or its id when it had none
     * @param value Value to set for the subjectId property.
     */
    public void setSubjectId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subjectId", value);
    }
    /**
     * Sets the visitors property value. The anonymous devices erased with the person, each with the namespace its id is in
     * @param value Value to set for the visitors property.
     */
    public void setVisitors(@jakarta.annotation.Nullable final java.util.List<ErasedVisitor> value) {
        this.backingStore.set("visitors", value);
    }
    /**
     * Composed type wrapper for classes {@link ContactErasedWebhookDataEmailHashMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactErasedWebhookDataEmailHash implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactErasedWebhookDataEmailHash} and sets the default values.
         */
        public ContactErasedWebhookDataEmailHash() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactErasedWebhookDataEmailHash}
         */
        @jakarta.annotation.Nonnull
        public static ContactErasedWebhookDataEmailHash createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactErasedWebhookDataEmailHash result = new ContactErasedWebhookDataEmailHash();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactErasedWebhookDataEmailHashMember1(new ContactErasedWebhookDataEmailHashMember1());
            }
            return result;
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
         * Gets the ContactErasedWebhookData_emailHashMember1 property value. Composed type representation for type {@link ContactErasedWebhookDataEmailHashMember1}
         * @return a {@link ContactErasedWebhookDataEmailHashMember1}
         */
        @jakarta.annotation.Nullable
        public ContactErasedWebhookDataEmailHashMember1 getContactErasedWebhookDataEmailHashMember1() {
            return this.backingStore.get("contactErasedWebhookDataEmailHashMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactErasedWebhookDataEmailHashMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactErasedWebhookDataEmailHashMember1());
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
                writer.writeObjectValue(null, this.getContactErasedWebhookDataEmailHashMember1());
            }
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
         * Sets the ContactErasedWebhookData_emailHashMember1 property value. Composed type representation for type {@link ContactErasedWebhookDataEmailHashMember1}
         * @param value Value to set for the ContactErasedWebhookData_emailHashMember1 property.
         */
        public void setContactErasedWebhookDataEmailHashMember1(@jakarta.annotation.Nullable final ContactErasedWebhookDataEmailHashMember1 value) {
            this.backingStore.set("contactErasedWebhookDataEmailHashMember1", value);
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
     * Composed type wrapper for classes {@link ContactErasedWebhookDataPhoneHashMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactErasedWebhookDataPhoneHash implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactErasedWebhookDataPhoneHash} and sets the default values.
         */
        public ContactErasedWebhookDataPhoneHash() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactErasedWebhookDataPhoneHash}
         */
        @jakarta.annotation.Nonnull
        public static ContactErasedWebhookDataPhoneHash createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactErasedWebhookDataPhoneHash result = new ContactErasedWebhookDataPhoneHash();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactErasedWebhookDataPhoneHashMember1(new ContactErasedWebhookDataPhoneHashMember1());
            }
            return result;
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
         * Gets the ContactErasedWebhookData_phoneHashMember1 property value. Composed type representation for type {@link ContactErasedWebhookDataPhoneHashMember1}
         * @return a {@link ContactErasedWebhookDataPhoneHashMember1}
         */
        @jakarta.annotation.Nullable
        public ContactErasedWebhookDataPhoneHashMember1 getContactErasedWebhookDataPhoneHashMember1() {
            return this.backingStore.get("contactErasedWebhookDataPhoneHashMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactErasedWebhookDataPhoneHashMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactErasedWebhookDataPhoneHashMember1());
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
                writer.writeObjectValue(null, this.getContactErasedWebhookDataPhoneHashMember1());
            }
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
         * Sets the ContactErasedWebhookData_phoneHashMember1 property value. Composed type representation for type {@link ContactErasedWebhookDataPhoneHashMember1}
         * @param value Value to set for the ContactErasedWebhookData_phoneHashMember1 property.
         */
        public void setContactErasedWebhookDataPhoneHashMember1(@jakarta.annotation.Nullable final ContactErasedWebhookDataPhoneHashMember1 value) {
            this.backingStore.set("contactErasedWebhookDataPhoneHashMember1", value);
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
