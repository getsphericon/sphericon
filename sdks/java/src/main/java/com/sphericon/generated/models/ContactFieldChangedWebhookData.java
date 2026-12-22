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
 * The data of `contact.field_changed`
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ContactFieldChangedWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ContactFieldChangedWebhookData} and sets the default values.
     */
    public ContactFieldChangedWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ContactFieldChangedWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static ContactFieldChangedWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ContactFieldChangedWebhookData();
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
     * Gets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the coreField property value. The coreField property
     * @return a {@link ContactCoreField}
     */
    @jakarta.annotation.Nullable
    public ContactCoreField getCoreField() {
        return this.backingStore.get("coreField");
    }
    /**
     * Gets the customFieldKey property value. The customFieldKey property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getCustomFieldKey() {
        return this.backingStore.get("customFieldKey");
    }
    /**
     * Gets the email property value. The email property
     * @return a {@link ContactFieldChangedWebhookDataEmail}
     */
    @jakarta.annotation.Nullable
    public ContactFieldChangedWebhookDataEmail getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getStringValue()); });
        deserializerMap.put("coreField", (n) -> { this.setCoreField(n.getEnumValue(ContactCoreField::forValue)); });
        deserializerMap.put("customFieldKey", (n) -> { this.setCustomFieldKey(n.getStringValue()); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(ContactFieldChangedWebhookDataEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("fieldKind", (n) -> { this.setFieldKind(n.getEnumValue(ContactEventFieldKind::forValue)); });
        deserializerMap.put("newValue", (n) -> { this.setNewValue(n.getObjectValue(ContactFieldChangedWebhookDataNewValue::createFromDiscriminatorValue)); });
        deserializerMap.put("operation", (n) -> { this.setOperation(n.getEnumValue(ContactFieldOperation::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the fieldKind property value. The fieldKind property
     * @return a {@link ContactEventFieldKind}
     */
    @jakarta.annotation.Nullable
    public ContactEventFieldKind getFieldKind() {
        return this.backingStore.get("fieldKind");
    }
    /**
     * Gets the newValue property value. The new typed value of a set operation. Omitted for a clear.
     * @return a {@link ContactFieldChangedWebhookDataNewValue}
     */
    @jakarta.annotation.Nullable
    public ContactFieldChangedWebhookDataNewValue getNewValue() {
        return this.backingStore.get("newValue");
    }
    /**
     * Gets the operation property value. The operation property
     * @return a {@link ContactFieldOperation}
     */
    @jakarta.annotation.Nullable
    public ContactFieldOperation getOperation() {
        return this.backingStore.get("operation");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("contactId", this.getContactId());
        writer.writeEnumValue("coreField", this.getCoreField());
        writer.writeStringValue("customFieldKey", this.getCustomFieldKey());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeEnumValue("fieldKind", this.getFieldKind());
        writer.writeObjectValue("newValue", this.getNewValue());
        writer.writeEnumValue("operation", this.getOperation());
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
     * Sets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the coreField property value. The coreField property
     * @param value Value to set for the coreField property.
     */
    public void setCoreField(@jakarta.annotation.Nullable final ContactCoreField value) {
        this.backingStore.set("coreField", value);
    }
    /**
     * Sets the customFieldKey property value. The customFieldKey property
     * @param value Value to set for the customFieldKey property.
     */
    public void setCustomFieldKey(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("customFieldKey", value);
    }
    /**
     * Sets the email property value. The email property
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final ContactFieldChangedWebhookDataEmail value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the fieldKind property value. The fieldKind property
     * @param value Value to set for the fieldKind property.
     */
    public void setFieldKind(@jakarta.annotation.Nullable final ContactEventFieldKind value) {
        this.backingStore.set("fieldKind", value);
    }
    /**
     * Sets the newValue property value. The new typed value of a set operation. Omitted for a clear.
     * @param value Value to set for the newValue property.
     */
    public void setNewValue(@jakarta.annotation.Nullable final ContactFieldChangedWebhookDataNewValue value) {
        this.backingStore.set("newValue", value);
    }
    /**
     * Sets the operation property value. The operation property
     * @param value Value to set for the operation property.
     */
    public void setOperation(@jakarta.annotation.Nullable final ContactFieldOperation value) {
        this.backingStore.set("operation", value);
    }
    /**
     * Composed type wrapper for classes {@link ContactFieldChangedWebhookDataEmailMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactFieldChangedWebhookDataEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactFieldChangedWebhookDataEmail} and sets the default values.
         */
        public ContactFieldChangedWebhookDataEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactFieldChangedWebhookDataEmail}
         */
        @jakarta.annotation.Nonnull
        public static ContactFieldChangedWebhookDataEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactFieldChangedWebhookDataEmail result = new ContactFieldChangedWebhookDataEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactFieldChangedWebhookDataEmailMember1(new ContactFieldChangedWebhookDataEmailMember1());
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
         * Gets the ContactFieldChangedWebhookData_emailMember1 property value. Composed type representation for type {@link ContactFieldChangedWebhookDataEmailMember1}
         * @return a {@link ContactFieldChangedWebhookDataEmailMember1}
         */
        @jakarta.annotation.Nullable
        public ContactFieldChangedWebhookDataEmailMember1 getContactFieldChangedWebhookDataEmailMember1() {
            return this.backingStore.get("contactFieldChangedWebhookDataEmailMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactFieldChangedWebhookDataEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactFieldChangedWebhookDataEmailMember1());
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
                writer.writeObjectValue(null, this.getContactFieldChangedWebhookDataEmailMember1());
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
         * Sets the ContactFieldChangedWebhookData_emailMember1 property value. Composed type representation for type {@link ContactFieldChangedWebhookDataEmailMember1}
         * @param value Value to set for the ContactFieldChangedWebhookData_emailMember1 property.
         */
        public void setContactFieldChangedWebhookDataEmailMember1(@jakarta.annotation.Nullable final ContactFieldChangedWebhookDataEmailMember1 value) {
            this.backingStore.set("contactFieldChangedWebhookDataEmailMember1", value);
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
     * Composed type wrapper for classes {@link Boolean}, {@link Double}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactFieldChangedWebhookDataNewValue implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactFieldChangedWebhookDataNewValue} and sets the default values.
         */
        public ContactFieldChangedWebhookDataNewValue() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactFieldChangedWebhookDataNewValue}
         */
        @jakarta.annotation.Nonnull
        public static ContactFieldChangedWebhookDataNewValue createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactFieldChangedWebhookDataNewValue result = new ContactFieldChangedWebhookDataNewValue();
            if (parseNode.getBooleanValue() != null) {
                result.setBoolean(parseNode.getBooleanValue());
            } else if (parseNode.getDoubleValue() != null) {
                result.setDouble(parseNode.getDoubleValue());
            } else if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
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
         * Gets the boolean property value. Composed type representation for type {@link Boolean}
         * @return a {@link Boolean}
         */
        @jakarta.annotation.Nullable
        public Boolean getBoolean() {
            return this.backingStore.get("boolean");
        }
        /**
         * Gets the double property value. Composed type representation for type {@link Double}
         * @return a {@link Double}
         */
        @jakarta.annotation.Nullable
        public Double getDouble() {
            return this.backingStore.get("double");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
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
            if (this.getBoolean() != null) {
                writer.writeBooleanValue(null, this.getBoolean());
            } else if (this.getDouble() != null) {
                writer.writeDoubleValue(null, this.getDouble());
            } else if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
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
         * Sets the boolean property value. Composed type representation for type {@link Boolean}
         * @param value Value to set for the boolean property.
         */
        public void setBoolean(@jakarta.annotation.Nullable final Boolean value) {
            this.backingStore.set("boolean", value);
        }
        /**
         * Sets the double property value. Composed type representation for type {@link Double}
         * @param value Value to set for the double property.
         */
        public void setDouble(@jakarta.annotation.Nullable final Double value) {
            this.backingStore.set("double", value);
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
