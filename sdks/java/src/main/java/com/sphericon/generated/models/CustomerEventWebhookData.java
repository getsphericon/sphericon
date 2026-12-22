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
 * The data of a customer&apos;s own Event, whose `type` is its action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CustomerEventWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CustomerEventWebhookData} and sets the default values.
     */
    public CustomerEventWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CustomerEventWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static CustomerEventWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CustomerEventWebhookData();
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
     * Gets the contactId property value. The Contact the Event resolved to; null for an anonymous Event
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the email property value. The email property
     * @return a {@link CustomerEventWebhookDataEmail}
     */
    @jakarta.annotation.Nullable
    public CustomerEventWebhookDataEmail getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(CustomerEventWebhookDataEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getObjectValue(CustomerEventWebhookDataPhone::createFromDiscriminatorValue)); });
        deserializerMap.put("properties", (n) -> { this.setProperties(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getObjectValue(CustomerEventWebhookDataSubjectId::createFromDiscriminatorValue)); });
        deserializerMap.put("visitorId", (n) -> { this.setVisitorId(n.getObjectValue(CustomerEventWebhookDataVisitorId::createFromDiscriminatorValue)); });
        deserializerMap.put("visitorNamespace", (n) -> { this.setVisitorNamespace(n.getObjectValue(CustomerEventWebhookDataVisitorNamespace::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the phone property value. The phone property
     * @return a {@link CustomerEventWebhookDataPhone}
     */
    @jakarta.annotation.Nullable
    public CustomerEventWebhookDataPhone getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the properties property value. The Event&apos;s properties, as they were sent
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getProperties() {
        return this.backingStore.get("properties");
    }
    /**
     * Gets the subjectId property value. The subject id the Event named
     * @return a {@link CustomerEventWebhookDataSubjectId}
     */
    @jakarta.annotation.Nullable
    public CustomerEventWebhookDataSubjectId getSubjectId() {
        return this.backingStore.get("subjectId");
    }
    /**
     * Gets the visitorId property value. The anonymous device the Event came from
     * @return a {@link CustomerEventWebhookDataVisitorId}
     */
    @jakarta.annotation.Nullable
    public CustomerEventWebhookDataVisitorId getVisitorId() {
        return this.backingStore.get("visitorId");
    }
    /**
     * Gets the visitorNamespace property value. The namespace of that visitor id; null when the Event has no visitor
     * @return a {@link CustomerEventWebhookDataVisitorNamespace}
     */
    @jakarta.annotation.Nullable
    public CustomerEventWebhookDataVisitorNamespace getVisitorNamespace() {
        return this.backingStore.get("visitorNamespace");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("contactId", this.getContactId());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeObjectValue("phone", this.getPhone());
        writer.writeObjectValue("properties", this.getProperties());
        writer.writeObjectValue("subjectId", this.getSubjectId());
        writer.writeObjectValue("visitorId", this.getVisitorId());
        writer.writeObjectValue("visitorNamespace", this.getVisitorNamespace());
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
     * Sets the contactId property value. The Contact the Event resolved to; null for an anonymous Event
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the email property value. The email property
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final CustomerEventWebhookDataEmail value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the phone property value. The phone property
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final CustomerEventWebhookDataPhone value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the properties property value. The Event&apos;s properties, as they were sent
     * @param value Value to set for the properties property.
     */
    public void setProperties(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("properties", value);
    }
    /**
     * Sets the subjectId property value. The subject id the Event named
     * @param value Value to set for the subjectId property.
     */
    public void setSubjectId(@jakarta.annotation.Nullable final CustomerEventWebhookDataSubjectId value) {
        this.backingStore.set("subjectId", value);
    }
    /**
     * Sets the visitorId property value. The anonymous device the Event came from
     * @param value Value to set for the visitorId property.
     */
    public void setVisitorId(@jakarta.annotation.Nullable final CustomerEventWebhookDataVisitorId value) {
        this.backingStore.set("visitorId", value);
    }
    /**
     * Sets the visitorNamespace property value. The namespace of that visitor id; null when the Event has no visitor
     * @param value Value to set for the visitorNamespace property.
     */
    public void setVisitorNamespace(@jakarta.annotation.Nullable final CustomerEventWebhookDataVisitorNamespace value) {
        this.backingStore.set("visitorNamespace", value);
    }
    /**
     * Composed type wrapper for classes {@link CustomerEventWebhookDataEmailMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CustomerEventWebhookDataEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CustomerEventWebhookDataEmail} and sets the default values.
         */
        public CustomerEventWebhookDataEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CustomerEventWebhookDataEmail}
         */
        @jakarta.annotation.Nonnull
        public static CustomerEventWebhookDataEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CustomerEventWebhookDataEmail result = new CustomerEventWebhookDataEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCustomerEventWebhookDataEmailMember1(new CustomerEventWebhookDataEmailMember1());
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
         * Gets the CustomerEventWebhookData_emailMember1 property value. Composed type representation for type {@link CustomerEventWebhookDataEmailMember1}
         * @return a {@link CustomerEventWebhookDataEmailMember1}
         */
        @jakarta.annotation.Nullable
        public CustomerEventWebhookDataEmailMember1 getCustomerEventWebhookDataEmailMember1() {
            return this.backingStore.get("customerEventWebhookDataEmailMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCustomerEventWebhookDataEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCustomerEventWebhookDataEmailMember1());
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
                writer.writeObjectValue(null, this.getCustomerEventWebhookDataEmailMember1());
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
         * Sets the CustomerEventWebhookData_emailMember1 property value. Composed type representation for type {@link CustomerEventWebhookDataEmailMember1}
         * @param value Value to set for the CustomerEventWebhookData_emailMember1 property.
         */
        public void setCustomerEventWebhookDataEmailMember1(@jakarta.annotation.Nullable final CustomerEventWebhookDataEmailMember1 value) {
            this.backingStore.set("customerEventWebhookDataEmailMember1", value);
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
     * Composed type wrapper for classes {@link CustomerEventWebhookDataPhoneMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CustomerEventWebhookDataPhone implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CustomerEventWebhookDataPhone} and sets the default values.
         */
        public CustomerEventWebhookDataPhone() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CustomerEventWebhookDataPhone}
         */
        @jakarta.annotation.Nonnull
        public static CustomerEventWebhookDataPhone createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CustomerEventWebhookDataPhone result = new CustomerEventWebhookDataPhone();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCustomerEventWebhookDataPhoneMember1(new CustomerEventWebhookDataPhoneMember1());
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
         * Gets the CustomerEventWebhookData_phoneMember1 property value. Composed type representation for type {@link CustomerEventWebhookDataPhoneMember1}
         * @return a {@link CustomerEventWebhookDataPhoneMember1}
         */
        @jakarta.annotation.Nullable
        public CustomerEventWebhookDataPhoneMember1 getCustomerEventWebhookDataPhoneMember1() {
            return this.backingStore.get("customerEventWebhookDataPhoneMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCustomerEventWebhookDataPhoneMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCustomerEventWebhookDataPhoneMember1());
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
                writer.writeObjectValue(null, this.getCustomerEventWebhookDataPhoneMember1());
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
         * Sets the CustomerEventWebhookData_phoneMember1 property value. Composed type representation for type {@link CustomerEventWebhookDataPhoneMember1}
         * @param value Value to set for the CustomerEventWebhookData_phoneMember1 property.
         */
        public void setCustomerEventWebhookDataPhoneMember1(@jakarta.annotation.Nullable final CustomerEventWebhookDataPhoneMember1 value) {
            this.backingStore.set("customerEventWebhookDataPhoneMember1", value);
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
     * Composed type wrapper for classes {@link CustomerEventWebhookDataSubjectIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CustomerEventWebhookDataSubjectId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CustomerEventWebhookDataSubjectId} and sets the default values.
         */
        public CustomerEventWebhookDataSubjectId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CustomerEventWebhookDataSubjectId}
         */
        @jakarta.annotation.Nonnull
        public static CustomerEventWebhookDataSubjectId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CustomerEventWebhookDataSubjectId result = new CustomerEventWebhookDataSubjectId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCustomerEventWebhookDataSubjectIdMember1(new CustomerEventWebhookDataSubjectIdMember1());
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
         * Gets the CustomerEventWebhookData_subjectIdMember1 property value. Composed type representation for type {@link CustomerEventWebhookDataSubjectIdMember1}
         * @return a {@link CustomerEventWebhookDataSubjectIdMember1}
         */
        @jakarta.annotation.Nullable
        public CustomerEventWebhookDataSubjectIdMember1 getCustomerEventWebhookDataSubjectIdMember1() {
            return this.backingStore.get("customerEventWebhookDataSubjectIdMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCustomerEventWebhookDataSubjectIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCustomerEventWebhookDataSubjectIdMember1());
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
                writer.writeObjectValue(null, this.getCustomerEventWebhookDataSubjectIdMember1());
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
         * Sets the CustomerEventWebhookData_subjectIdMember1 property value. Composed type representation for type {@link CustomerEventWebhookDataSubjectIdMember1}
         * @param value Value to set for the CustomerEventWebhookData_subjectIdMember1 property.
         */
        public void setCustomerEventWebhookDataSubjectIdMember1(@jakarta.annotation.Nullable final CustomerEventWebhookDataSubjectIdMember1 value) {
            this.backingStore.set("customerEventWebhookDataSubjectIdMember1", value);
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
     * Composed type wrapper for classes {@link CustomerEventWebhookDataVisitorIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CustomerEventWebhookDataVisitorId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CustomerEventWebhookDataVisitorId} and sets the default values.
         */
        public CustomerEventWebhookDataVisitorId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CustomerEventWebhookDataVisitorId}
         */
        @jakarta.annotation.Nonnull
        public static CustomerEventWebhookDataVisitorId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CustomerEventWebhookDataVisitorId result = new CustomerEventWebhookDataVisitorId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCustomerEventWebhookDataVisitorIdMember1(new CustomerEventWebhookDataVisitorIdMember1());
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
         * Gets the CustomerEventWebhookData_visitorIdMember1 property value. Composed type representation for type {@link CustomerEventWebhookDataVisitorIdMember1}
         * @return a {@link CustomerEventWebhookDataVisitorIdMember1}
         */
        @jakarta.annotation.Nullable
        public CustomerEventWebhookDataVisitorIdMember1 getCustomerEventWebhookDataVisitorIdMember1() {
            return this.backingStore.get("customerEventWebhookDataVisitorIdMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCustomerEventWebhookDataVisitorIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCustomerEventWebhookDataVisitorIdMember1());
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
                writer.writeObjectValue(null, this.getCustomerEventWebhookDataVisitorIdMember1());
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
         * Sets the CustomerEventWebhookData_visitorIdMember1 property value. Composed type representation for type {@link CustomerEventWebhookDataVisitorIdMember1}
         * @param value Value to set for the CustomerEventWebhookData_visitorIdMember1 property.
         */
        public void setCustomerEventWebhookDataVisitorIdMember1(@jakarta.annotation.Nullable final CustomerEventWebhookDataVisitorIdMember1 value) {
            this.backingStore.set("customerEventWebhookDataVisitorIdMember1", value);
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
     * Composed type wrapper for classes {@link CustomerEventWebhookDataVisitorNamespaceMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CustomerEventWebhookDataVisitorNamespace implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CustomerEventWebhookDataVisitorNamespace} and sets the default values.
         */
        public CustomerEventWebhookDataVisitorNamespace() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CustomerEventWebhookDataVisitorNamespace}
         */
        @jakarta.annotation.Nonnull
        public static CustomerEventWebhookDataVisitorNamespace createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CustomerEventWebhookDataVisitorNamespace result = new CustomerEventWebhookDataVisitorNamespace();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCustomerEventWebhookDataVisitorNamespaceMember1(new CustomerEventWebhookDataVisitorNamespaceMember1());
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
         * Gets the CustomerEventWebhookData_visitorNamespaceMember1 property value. Composed type representation for type {@link CustomerEventWebhookDataVisitorNamespaceMember1}
         * @return a {@link CustomerEventWebhookDataVisitorNamespaceMember1}
         */
        @jakarta.annotation.Nullable
        public CustomerEventWebhookDataVisitorNamespaceMember1 getCustomerEventWebhookDataVisitorNamespaceMember1() {
            return this.backingStore.get("customerEventWebhookDataVisitorNamespaceMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCustomerEventWebhookDataVisitorNamespaceMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCustomerEventWebhookDataVisitorNamespaceMember1());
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
                writer.writeObjectValue(null, this.getCustomerEventWebhookDataVisitorNamespaceMember1());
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
         * Sets the CustomerEventWebhookData_visitorNamespaceMember1 property value. Composed type representation for type {@link CustomerEventWebhookDataVisitorNamespaceMember1}
         * @param value Value to set for the CustomerEventWebhookData_visitorNamespaceMember1 property.
         */
        public void setCustomerEventWebhookDataVisitorNamespaceMember1(@jakarta.annotation.Nullable final CustomerEventWebhookDataVisitorNamespaceMember1 value) {
            this.backingStore.set("customerEventWebhookDataVisitorNamespaceMember1", value);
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
