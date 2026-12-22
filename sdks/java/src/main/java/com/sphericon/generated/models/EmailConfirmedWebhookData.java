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
 * The data of `email.confirmed` (ADR 0013)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EmailConfirmedWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EmailConfirmedWebhookData} and sets the default values.
     */
    public EmailConfirmedWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EmailConfirmedWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static EmailConfirmedWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EmailConfirmedWebhookData();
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
     * Gets the brand property value. The brand the person agreed to hear from, on an imported Confirmation
     * @return a {@link EmailConfirmedWebhookDataBrand}
     */
    @jakarta.annotation.Nullable
    public EmailConfirmedWebhookDataBrand getBrand() {
        return this.backingStore.get("brand");
    }
    /**
     * Gets the contactId property value. The contactId property
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the email property value. The confirmed address
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("brand", (n) -> { this.setBrand(n.getObjectValue(EmailConfirmedWebhookDataBrand::createFromDiscriminatorValue)); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getStringValue()); });
        deserializerMap.put("ip", (n) -> { this.setIp(n.getObjectValue(EmailConfirmedWebhookDataIp::createFromDiscriminatorValue)); });
        deserializerMap.put("provenance", (n) -> { this.setProvenance(n.getEnumValue(ConfirmationProvenance::forValue)); });
        deserializerMap.put("source", (n) -> { this.setSource(n.getObjectValue(EmailConfirmedWebhookDataSource::createFromDiscriminatorValue)); });
        deserializerMap.put("wording", (n) -> { this.setWording(n.getObjectValue(EmailConfirmedWebhookDataWording::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the ip property value. The confirming client&apos;s address, on a double opt-in
     * @return a {@link EmailConfirmedWebhookDataIp}
     */
    @jakarta.annotation.Nullable
    public EmailConfirmedWebhookDataIp getIp() {
        return this.backingStore.get("ip");
    }
    /**
     * Gets the provenance property value. How a Confirmation was obtained, strongest first: a double opt-in (the person clicked the link), a keyword (the person texted START), imported (consent an API client or an import collected itself, with its evidence), grandfathered (a prior basis asserted when confirmed opt-in was turned on), carried (the email Confirmation of the Contact&apos;s previous address, which followed it to a new one; the weakest). A Confirmation is replaced only by a stronger one.
     * @return a {@link ConfirmationProvenance}
     */
    @jakarta.annotation.Nullable
    public ConfirmationProvenance getProvenance() {
        return this.backingStore.get("provenance");
    }
    /**
     * Gets the source property value. Where the consent was collected, on an imported Confirmation
     * @return a {@link EmailConfirmedWebhookDataSource}
     */
    @jakarta.annotation.Nullable
    public EmailConfirmedWebhookDataSource getSource() {
        return this.backingStore.get("source");
    }
    /**
     * Gets the wording property value. The wording the person was shown, on an imported Confirmation
     * @return a {@link EmailConfirmedWebhookDataWording}
     */
    @jakarta.annotation.Nullable
    public EmailConfirmedWebhookDataWording getWording() {
        return this.backingStore.get("wording");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("brand", this.getBrand());
        writer.writeObjectValue("contactId", this.getContactId());
        writer.writeStringValue("email", this.getEmail());
        writer.writeObjectValue("ip", this.getIp());
        writer.writeEnumValue("provenance", this.getProvenance());
        writer.writeObjectValue("source", this.getSource());
        writer.writeObjectValue("wording", this.getWording());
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
     * Sets the brand property value. The brand the person agreed to hear from, on an imported Confirmation
     * @param value Value to set for the brand property.
     */
    public void setBrand(@jakarta.annotation.Nullable final EmailConfirmedWebhookDataBrand value) {
        this.backingStore.set("brand", value);
    }
    /**
     * Sets the contactId property value. The contactId property
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the email property value. The confirmed address
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the ip property value. The confirming client&apos;s address, on a double opt-in
     * @param value Value to set for the ip property.
     */
    public void setIp(@jakarta.annotation.Nullable final EmailConfirmedWebhookDataIp value) {
        this.backingStore.set("ip", value);
    }
    /**
     * Sets the provenance property value. How a Confirmation was obtained, strongest first: a double opt-in (the person clicked the link), a keyword (the person texted START), imported (consent an API client or an import collected itself, with its evidence), grandfathered (a prior basis asserted when confirmed opt-in was turned on), carried (the email Confirmation of the Contact&apos;s previous address, which followed it to a new one; the weakest). A Confirmation is replaced only by a stronger one.
     * @param value Value to set for the provenance property.
     */
    public void setProvenance(@jakarta.annotation.Nullable final ConfirmationProvenance value) {
        this.backingStore.set("provenance", value);
    }
    /**
     * Sets the source property value. Where the consent was collected, on an imported Confirmation
     * @param value Value to set for the source property.
     */
    public void setSource(@jakarta.annotation.Nullable final EmailConfirmedWebhookDataSource value) {
        this.backingStore.set("source", value);
    }
    /**
     * Sets the wording property value. The wording the person was shown, on an imported Confirmation
     * @param value Value to set for the wording property.
     */
    public void setWording(@jakarta.annotation.Nullable final EmailConfirmedWebhookDataWording value) {
        this.backingStore.set("wording", value);
    }
    /**
     * Composed type wrapper for classes {@link EmailConfirmedWebhookDataBrandMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailConfirmedWebhookDataBrand implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailConfirmedWebhookDataBrand} and sets the default values.
         */
        public EmailConfirmedWebhookDataBrand() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailConfirmedWebhookDataBrand}
         */
        @jakarta.annotation.Nonnull
        public static EmailConfirmedWebhookDataBrand createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailConfirmedWebhookDataBrand result = new EmailConfirmedWebhookDataBrand();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailConfirmedWebhookDataBrandMember1(new EmailConfirmedWebhookDataBrandMember1());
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
         * Gets the EmailConfirmedWebhookData_brandMember1 property value. Composed type representation for type {@link EmailConfirmedWebhookDataBrandMember1}
         * @return a {@link EmailConfirmedWebhookDataBrandMember1}
         */
        @jakarta.annotation.Nullable
        public EmailConfirmedWebhookDataBrandMember1 getEmailConfirmedWebhookDataBrandMember1() {
            return this.backingStore.get("emailConfirmedWebhookDataBrandMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailConfirmedWebhookDataBrandMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailConfirmedWebhookDataBrandMember1());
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
                writer.writeObjectValue(null, this.getEmailConfirmedWebhookDataBrandMember1());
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
         * Sets the EmailConfirmedWebhookData_brandMember1 property value. Composed type representation for type {@link EmailConfirmedWebhookDataBrandMember1}
         * @param value Value to set for the EmailConfirmedWebhookData_brandMember1 property.
         */
        public void setEmailConfirmedWebhookDataBrandMember1(@jakarta.annotation.Nullable final EmailConfirmedWebhookDataBrandMember1 value) {
            this.backingStore.set("emailConfirmedWebhookDataBrandMember1", value);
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
     * Composed type wrapper for classes {@link EmailConfirmedWebhookDataIpMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailConfirmedWebhookDataIp implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailConfirmedWebhookDataIp} and sets the default values.
         */
        public EmailConfirmedWebhookDataIp() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailConfirmedWebhookDataIp}
         */
        @jakarta.annotation.Nonnull
        public static EmailConfirmedWebhookDataIp createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailConfirmedWebhookDataIp result = new EmailConfirmedWebhookDataIp();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailConfirmedWebhookDataIpMember1(new EmailConfirmedWebhookDataIpMember1());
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
         * Gets the EmailConfirmedWebhookData_ipMember1 property value. Composed type representation for type {@link EmailConfirmedWebhookDataIpMember1}
         * @return a {@link EmailConfirmedWebhookDataIpMember1}
         */
        @jakarta.annotation.Nullable
        public EmailConfirmedWebhookDataIpMember1 getEmailConfirmedWebhookDataIpMember1() {
            return this.backingStore.get("emailConfirmedWebhookDataIpMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailConfirmedWebhookDataIpMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailConfirmedWebhookDataIpMember1());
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
                writer.writeObjectValue(null, this.getEmailConfirmedWebhookDataIpMember1());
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
         * Sets the EmailConfirmedWebhookData_ipMember1 property value. Composed type representation for type {@link EmailConfirmedWebhookDataIpMember1}
         * @param value Value to set for the EmailConfirmedWebhookData_ipMember1 property.
         */
        public void setEmailConfirmedWebhookDataIpMember1(@jakarta.annotation.Nullable final EmailConfirmedWebhookDataIpMember1 value) {
            this.backingStore.set("emailConfirmedWebhookDataIpMember1", value);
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
     * Composed type wrapper for classes {@link EmailConfirmedWebhookDataSourceMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailConfirmedWebhookDataSource implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailConfirmedWebhookDataSource} and sets the default values.
         */
        public EmailConfirmedWebhookDataSource() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailConfirmedWebhookDataSource}
         */
        @jakarta.annotation.Nonnull
        public static EmailConfirmedWebhookDataSource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailConfirmedWebhookDataSource result = new EmailConfirmedWebhookDataSource();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailConfirmedWebhookDataSourceMember1(new EmailConfirmedWebhookDataSourceMember1());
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
         * Gets the EmailConfirmedWebhookData_sourceMember1 property value. Composed type representation for type {@link EmailConfirmedWebhookDataSourceMember1}
         * @return a {@link EmailConfirmedWebhookDataSourceMember1}
         */
        @jakarta.annotation.Nullable
        public EmailConfirmedWebhookDataSourceMember1 getEmailConfirmedWebhookDataSourceMember1() {
            return this.backingStore.get("emailConfirmedWebhookDataSourceMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailConfirmedWebhookDataSourceMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailConfirmedWebhookDataSourceMember1());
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
                writer.writeObjectValue(null, this.getEmailConfirmedWebhookDataSourceMember1());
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
         * Sets the EmailConfirmedWebhookData_sourceMember1 property value. Composed type representation for type {@link EmailConfirmedWebhookDataSourceMember1}
         * @param value Value to set for the EmailConfirmedWebhookData_sourceMember1 property.
         */
        public void setEmailConfirmedWebhookDataSourceMember1(@jakarta.annotation.Nullable final EmailConfirmedWebhookDataSourceMember1 value) {
            this.backingStore.set("emailConfirmedWebhookDataSourceMember1", value);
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
     * Composed type wrapper for classes {@link EmailConfirmedWebhookDataWordingMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailConfirmedWebhookDataWording implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailConfirmedWebhookDataWording} and sets the default values.
         */
        public EmailConfirmedWebhookDataWording() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailConfirmedWebhookDataWording}
         */
        @jakarta.annotation.Nonnull
        public static EmailConfirmedWebhookDataWording createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailConfirmedWebhookDataWording result = new EmailConfirmedWebhookDataWording();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailConfirmedWebhookDataWordingMember1(new EmailConfirmedWebhookDataWordingMember1());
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
         * Gets the EmailConfirmedWebhookData_wordingMember1 property value. Composed type representation for type {@link EmailConfirmedWebhookDataWordingMember1}
         * @return a {@link EmailConfirmedWebhookDataWordingMember1}
         */
        @jakarta.annotation.Nullable
        public EmailConfirmedWebhookDataWordingMember1 getEmailConfirmedWebhookDataWordingMember1() {
            return this.backingStore.get("emailConfirmedWebhookDataWordingMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailConfirmedWebhookDataWordingMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailConfirmedWebhookDataWordingMember1());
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
                writer.writeObjectValue(null, this.getEmailConfirmedWebhookDataWordingMember1());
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
         * Sets the EmailConfirmedWebhookData_wordingMember1 property value. Composed type representation for type {@link EmailConfirmedWebhookDataWordingMember1}
         * @param value Value to set for the EmailConfirmedWebhookData_wordingMember1 property.
         */
        public void setEmailConfirmedWebhookDataWordingMember1(@jakarta.annotation.Nullable final EmailConfirmedWebhookDataWordingMember1 value) {
            this.backingStore.set("emailConfirmedWebhookDataWordingMember1", value);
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
