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
 * The data of `telegram.unbound`
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TelegramUnboundWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TelegramUnboundWebhookData} and sets the default values.
     */
    public TelegramUnboundWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TelegramUnboundWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static TelegramUnboundWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TelegramUnboundWebhookData();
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
     * Gets the email property value. The email property
     * @return a {@link TelegramUnboundWebhookDataEmail}
     */
    @jakarta.annotation.Nullable
    public TelegramUnboundWebhookDataEmail getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getStringValue()); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(TelegramUnboundWebhookDataEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getStringValue()); });
        deserializerMap.put("machine", (n) -> { this.setMachine(n.getBooleanValue()); });
        deserializerMap.put("via", (n) -> { this.setVia(n.getEnumValue(TelegramUnboundVia::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the integrationId property value. The Telegram bot&apos;s Integration
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getIntegrationId() {
        return this.backingStore.get("integrationId");
    }
    /**
     * Gets the machine property value. Set on `gone`, a machine observation (ADR 0301)
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getMachine() {
        return this.backingStore.get("machine");
    }
    /**
     * Gets the via property value. Why the Contact lost the chat
     * @return a {@link TelegramUnboundVia}
     */
    @jakarta.annotation.Nullable
    public TelegramUnboundVia getVia() {
        return this.backingStore.get("via");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("contactId", this.getContactId());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeStringValue("integrationId", this.getIntegrationId());
        writer.writeBooleanValue("machine", this.getMachine());
        writer.writeEnumValue("via", this.getVia());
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
     * Sets the email property value. The email property
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final TelegramUnboundWebhookDataEmail value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the integrationId property value. The Telegram bot&apos;s Integration
     * @param value Value to set for the integrationId property.
     */
    public void setIntegrationId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("integrationId", value);
    }
    /**
     * Sets the machine property value. Set on `gone`, a machine observation (ADR 0301)
     * @param value Value to set for the machine property.
     */
    public void setMachine(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("machine", value);
    }
    /**
     * Sets the via property value. Why the Contact lost the chat
     * @param value Value to set for the via property.
     */
    public void setVia(@jakarta.annotation.Nullable final TelegramUnboundVia value) {
        this.backingStore.set("via", value);
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link TelegramUnboundWebhookDataEmailMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class TelegramUnboundWebhookDataEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link TelegramUnboundWebhookDataEmail} and sets the default values.
         */
        public TelegramUnboundWebhookDataEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link TelegramUnboundWebhookDataEmail}
         */
        @jakarta.annotation.Nonnull
        public static TelegramUnboundWebhookDataEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final TelegramUnboundWebhookDataEmail result = new TelegramUnboundWebhookDataEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setTelegramUnboundWebhookDataEmailMember1(new TelegramUnboundWebhookDataEmailMember1());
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
            if (this.getTelegramUnboundWebhookDataEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getTelegramUnboundWebhookDataEmailMember1());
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
         * Gets the TelegramUnboundWebhookData_emailMember1 property value. Composed type representation for type {@link TelegramUnboundWebhookDataEmailMember1}
         * @return a {@link TelegramUnboundWebhookDataEmailMember1}
         */
        @jakarta.annotation.Nullable
        public TelegramUnboundWebhookDataEmailMember1 getTelegramUnboundWebhookDataEmailMember1() {
            return this.backingStore.get("telegramUnboundWebhookDataEmailMember1");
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
                writer.writeObjectValue(null, this.getTelegramUnboundWebhookDataEmailMember1());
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
        /**
         * Sets the TelegramUnboundWebhookData_emailMember1 property value. Composed type representation for type {@link TelegramUnboundWebhookDataEmailMember1}
         * @param value Value to set for the TelegramUnboundWebhookData_emailMember1 property.
         */
        public void setTelegramUnboundWebhookDataEmailMember1(@jakarta.annotation.Nullable final TelegramUnboundWebhookDataEmailMember1 value) {
            this.backingStore.set("telegramUnboundWebhookDataEmailMember1", value);
        }
    }
}
