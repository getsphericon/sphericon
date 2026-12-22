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
 * The data of `sms.confirmed` (ADR 0077)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SmsConfirmedWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SmsConfirmedWebhookData} and sets the default values.
     */
    public SmsConfirmedWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SmsConfirmedWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static SmsConfirmedWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SmsConfirmedWebhookData();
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
     * @return a {@link SmsConfirmedWebhookDataBrand}
     */
    @jakarta.annotation.Nullable
    public SmsConfirmedWebhookDataBrand getBrand() {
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("brand", (n) -> { this.setBrand(n.getObjectValue(SmsConfirmedWebhookDataBrand::createFromDiscriminatorValue)); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("liftedRefusal", (n) -> { this.setLiftedRefusal(n.getObjectValue(SmsConfirmedWebhookDataLiftedRefusal::createFromDiscriminatorValue)); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getStringValue()); });
        deserializerMap.put("provenance", (n) -> { this.setProvenance(n.getEnumValue(ConfirmationProvenance::forValue)); });
        deserializerMap.put("source", (n) -> { this.setSource(n.getObjectValue(SmsConfirmedWebhookDataSource::createFromDiscriminatorValue)); });
        deserializerMap.put("wording", (n) -> { this.setWording(n.getObjectValue(SmsConfirmedWebhookDataWording::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the liftedRefusal property value. Whether a keyword Confirmation also lifted an SMS opt-out. Null for imported and earlier proof.
     * @return a {@link SmsConfirmedWebhookDataLiftedRefusal}
     */
    @jakarta.annotation.Nullable
    public SmsConfirmedWebhookDataLiftedRefusal getLiftedRefusal() {
        return this.backingStore.get("liftedRefusal");
    }
    /**
     * Gets the phone property value. The confirmed number in E.164
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPhone() {
        return this.backingStore.get("phone");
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
     * @return a {@link SmsConfirmedWebhookDataSource}
     */
    @jakarta.annotation.Nullable
    public SmsConfirmedWebhookDataSource getSource() {
        return this.backingStore.get("source");
    }
    /**
     * Gets the wording property value. The wording the person was shown, on an imported Confirmation
     * @return a {@link SmsConfirmedWebhookDataWording}
     */
    @jakarta.annotation.Nullable
    public SmsConfirmedWebhookDataWording getWording() {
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
        writer.writeObjectValue("liftedRefusal", this.getLiftedRefusal());
        writer.writeStringValue("phone", this.getPhone());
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
    public void setBrand(@jakarta.annotation.Nullable final SmsConfirmedWebhookDataBrand value) {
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
     * Sets the liftedRefusal property value. Whether a keyword Confirmation also lifted an SMS opt-out. Null for imported and earlier proof.
     * @param value Value to set for the liftedRefusal property.
     */
    public void setLiftedRefusal(@jakarta.annotation.Nullable final SmsConfirmedWebhookDataLiftedRefusal value) {
        this.backingStore.set("liftedRefusal", value);
    }
    /**
     * Sets the phone property value. The confirmed number in E.164
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("phone", value);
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
    public void setSource(@jakarta.annotation.Nullable final SmsConfirmedWebhookDataSource value) {
        this.backingStore.set("source", value);
    }
    /**
     * Sets the wording property value. The wording the person was shown, on an imported Confirmation
     * @param value Value to set for the wording property.
     */
    public void setWording(@jakarta.annotation.Nullable final SmsConfirmedWebhookDataWording value) {
        this.backingStore.set("wording", value);
    }
    /**
     * Composed type wrapper for classes {@link SmsConfirmedWebhookDataBrandMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SmsConfirmedWebhookDataBrand implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SmsConfirmedWebhookDataBrand} and sets the default values.
         */
        public SmsConfirmedWebhookDataBrand() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SmsConfirmedWebhookDataBrand}
         */
        @jakarta.annotation.Nonnull
        public static SmsConfirmedWebhookDataBrand createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SmsConfirmedWebhookDataBrand result = new SmsConfirmedWebhookDataBrand();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSmsConfirmedWebhookDataBrandMember1(new SmsConfirmedWebhookDataBrandMember1());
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
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getSmsConfirmedWebhookDataBrandMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSmsConfirmedWebhookDataBrandMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SmsConfirmedWebhookData_brandMember1 property value. Composed type representation for type {@link SmsConfirmedWebhookDataBrandMember1}
         * @return a {@link SmsConfirmedWebhookDataBrandMember1}
         */
        @jakarta.annotation.Nullable
        public SmsConfirmedWebhookDataBrandMember1 getSmsConfirmedWebhookDataBrandMember1() {
            return this.backingStore.get("smsConfirmedWebhookDataBrandMember1");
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
                writer.writeObjectValue(null, this.getSmsConfirmedWebhookDataBrandMember1());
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
         * Sets the SmsConfirmedWebhookData_brandMember1 property value. Composed type representation for type {@link SmsConfirmedWebhookDataBrandMember1}
         * @param value Value to set for the SmsConfirmedWebhookData_brandMember1 property.
         */
        public void setSmsConfirmedWebhookDataBrandMember1(@jakarta.annotation.Nullable final SmsConfirmedWebhookDataBrandMember1 value) {
            this.backingStore.set("smsConfirmedWebhookDataBrandMember1", value);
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
     * Composed type wrapper for classes {@link Boolean}, {@link SmsConfirmedWebhookDataLiftedRefusalMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SmsConfirmedWebhookDataLiftedRefusal implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SmsConfirmedWebhookDataLiftedRefusal} and sets the default values.
         */
        public SmsConfirmedWebhookDataLiftedRefusal() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SmsConfirmedWebhookDataLiftedRefusal}
         */
        @jakarta.annotation.Nonnull
        public static SmsConfirmedWebhookDataLiftedRefusal createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SmsConfirmedWebhookDataLiftedRefusal result = new SmsConfirmedWebhookDataLiftedRefusal();
            if (parseNode.getBooleanValue() != null) {
                result.setBoolean(parseNode.getBooleanValue());
            } else {
                result.setSmsConfirmedWebhookDataLiftedRefusalMember1(new SmsConfirmedWebhookDataLiftedRefusalMember1());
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
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getSmsConfirmedWebhookDataLiftedRefusalMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSmsConfirmedWebhookDataLiftedRefusalMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SmsConfirmedWebhookData_liftedRefusalMember1 property value. Composed type representation for type {@link SmsConfirmedWebhookDataLiftedRefusalMember1}
         * @return a {@link SmsConfirmedWebhookDataLiftedRefusalMember1}
         */
        @jakarta.annotation.Nullable
        public SmsConfirmedWebhookDataLiftedRefusalMember1 getSmsConfirmedWebhookDataLiftedRefusalMember1() {
            return this.backingStore.get("smsConfirmedWebhookDataLiftedRefusalMember1");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getBoolean() != null) {
                writer.writeBooleanValue(null, this.getBoolean());
            } else {
                writer.writeObjectValue(null, this.getSmsConfirmedWebhookDataLiftedRefusalMember1());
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
         * Sets the SmsConfirmedWebhookData_liftedRefusalMember1 property value. Composed type representation for type {@link SmsConfirmedWebhookDataLiftedRefusalMember1}
         * @param value Value to set for the SmsConfirmedWebhookData_liftedRefusalMember1 property.
         */
        public void setSmsConfirmedWebhookDataLiftedRefusalMember1(@jakarta.annotation.Nullable final SmsConfirmedWebhookDataLiftedRefusalMember1 value) {
            this.backingStore.set("smsConfirmedWebhookDataLiftedRefusalMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link SmsConfirmedWebhookDataSourceMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SmsConfirmedWebhookDataSource implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SmsConfirmedWebhookDataSource} and sets the default values.
         */
        public SmsConfirmedWebhookDataSource() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SmsConfirmedWebhookDataSource}
         */
        @jakarta.annotation.Nonnull
        public static SmsConfirmedWebhookDataSource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SmsConfirmedWebhookDataSource result = new SmsConfirmedWebhookDataSource();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSmsConfirmedWebhookDataSourceMember1(new SmsConfirmedWebhookDataSourceMember1());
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
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getSmsConfirmedWebhookDataSourceMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSmsConfirmedWebhookDataSourceMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SmsConfirmedWebhookData_sourceMember1 property value. Composed type representation for type {@link SmsConfirmedWebhookDataSourceMember1}
         * @return a {@link SmsConfirmedWebhookDataSourceMember1}
         */
        @jakarta.annotation.Nullable
        public SmsConfirmedWebhookDataSourceMember1 getSmsConfirmedWebhookDataSourceMember1() {
            return this.backingStore.get("smsConfirmedWebhookDataSourceMember1");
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
                writer.writeObjectValue(null, this.getSmsConfirmedWebhookDataSourceMember1());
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
         * Sets the SmsConfirmedWebhookData_sourceMember1 property value. Composed type representation for type {@link SmsConfirmedWebhookDataSourceMember1}
         * @param value Value to set for the SmsConfirmedWebhookData_sourceMember1 property.
         */
        public void setSmsConfirmedWebhookDataSourceMember1(@jakarta.annotation.Nullable final SmsConfirmedWebhookDataSourceMember1 value) {
            this.backingStore.set("smsConfirmedWebhookDataSourceMember1", value);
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
     * Composed type wrapper for classes {@link SmsConfirmedWebhookDataWordingMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SmsConfirmedWebhookDataWording implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SmsConfirmedWebhookDataWording} and sets the default values.
         */
        public SmsConfirmedWebhookDataWording() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SmsConfirmedWebhookDataWording}
         */
        @jakarta.annotation.Nonnull
        public static SmsConfirmedWebhookDataWording createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SmsConfirmedWebhookDataWording result = new SmsConfirmedWebhookDataWording();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSmsConfirmedWebhookDataWordingMember1(new SmsConfirmedWebhookDataWordingMember1());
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
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getSmsConfirmedWebhookDataWordingMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSmsConfirmedWebhookDataWordingMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SmsConfirmedWebhookData_wordingMember1 property value. Composed type representation for type {@link SmsConfirmedWebhookDataWordingMember1}
         * @return a {@link SmsConfirmedWebhookDataWordingMember1}
         */
        @jakarta.annotation.Nullable
        public SmsConfirmedWebhookDataWordingMember1 getSmsConfirmedWebhookDataWordingMember1() {
            return this.backingStore.get("smsConfirmedWebhookDataWordingMember1");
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
                writer.writeObjectValue(null, this.getSmsConfirmedWebhookDataWordingMember1());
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
         * Sets the SmsConfirmedWebhookData_wordingMember1 property value. Composed type representation for type {@link SmsConfirmedWebhookDataWordingMember1}
         * @param value Value to set for the SmsConfirmedWebhookData_wordingMember1 property.
         */
        public void setSmsConfirmedWebhookDataWordingMember1(@jakarta.annotation.Nullable final SmsConfirmedWebhookDataWordingMember1 value) {
            this.backingStore.set("smsConfirmedWebhookDataWordingMember1", value);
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
