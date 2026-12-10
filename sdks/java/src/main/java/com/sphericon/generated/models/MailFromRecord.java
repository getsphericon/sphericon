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
 * A DNS record to publish for a custom MAIL FROM, and the result of its last lookup
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class MailFromRecord implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link MailFromRecord} and sets the default values.
     */
    public MailFromRecord() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link MailFromRecord}
     */
    @jakarta.annotation.Nonnull
    public static MailFromRecord createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new MailFromRecord();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("found", (n) -> { this.setFound(n.getObjectValue(MailFromRecordFound::createFromDiscriminatorValue)); });
        deserializerMap.put("host", (n) -> { this.setHost(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(MailFromRecordType::forValue)); });
        deserializerMap.put("value", (n) -> { this.setValue(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the found property value. Whether DNS has this record; null when the lookup could not answer
     * @return a {@link MailFromRecordFound}
     */
    @jakarta.annotation.Nullable
    public MailFromRecordFound getFound() {
        return this.backingStore.get("found");
    }
    /**
     * Gets the host property value. The custom MAIL FROM subdomain, configured or recommended
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getHost() {
        return this.backingStore.get("host");
    }
    /**
     * Gets the type property value. The MX or SPF TXT record
     * @return a {@link MailFromRecordType}
     */
    @jakarta.annotation.Nullable
    public MailFromRecordType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the value property value. The value to publish, including the priority for an MX record
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getValue() {
        return this.backingStore.get("value");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("found", this.getFound());
        writer.writeStringValue("host", this.getHost());
        writer.writeEnumValue("type", this.getType());
        writer.writeStringValue("value", this.getValue());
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
     * Sets the found property value. Whether DNS has this record; null when the lookup could not answer
     * @param value Value to set for the found property.
     */
    public void setFound(@jakarta.annotation.Nullable final MailFromRecordFound value) {
        this.backingStore.set("found", value);
    }
    /**
     * Sets the host property value. The custom MAIL FROM subdomain, configured or recommended
     * @param value Value to set for the host property.
     */
    public void setHost(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("host", value);
    }
    /**
     * Sets the type property value. The MX or SPF TXT record
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final MailFromRecordType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the value property value. The value to publish, including the priority for an MX record
     * @param value Value to set for the value property.
     */
    public void setValue(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("value", value);
    }
    /**
     * Composed type wrapper for classes {@link Boolean}, {@link MailFromRecordFoundMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MailFromRecordFound implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MailFromRecordFound} and sets the default values.
         */
        public MailFromRecordFound() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MailFromRecordFound}
         */
        @jakarta.annotation.Nonnull
        public static MailFromRecordFound createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MailFromRecordFound result = new MailFromRecordFound();
            if (parseNode.getBooleanValue() != null) {
                result.setBoolean(parseNode.getBooleanValue());
            } else {
                result.setMailFromRecordFoundMember1(new MailFromRecordFoundMember1());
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
            if (this.getMailFromRecordFoundMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMailFromRecordFoundMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MailFromRecord_foundMember1 property value. Composed type representation for type {@link MailFromRecordFoundMember1}
         * @return a {@link MailFromRecordFoundMember1}
         */
        @jakarta.annotation.Nullable
        public MailFromRecordFoundMember1 getMailFromRecordFoundMember1() {
            return this.backingStore.get("mailFromRecordFoundMember1");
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
                writer.writeObjectValue(null, this.getMailFromRecordFoundMember1());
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
         * Sets the MailFromRecord_foundMember1 property value. Composed type representation for type {@link MailFromRecordFoundMember1}
         * @param value Value to set for the MailFromRecord_foundMember1 property.
         */
        public void setMailFromRecordFoundMember1(@jakarta.annotation.Nullable final MailFromRecordFoundMember1 value) {
            this.backingStore.set("mailFromRecordFoundMember1", value);
        }
    }
}
