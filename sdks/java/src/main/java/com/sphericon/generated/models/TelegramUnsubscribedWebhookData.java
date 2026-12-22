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
 * The data of `telegram.unsubscribed`
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TelegramUnsubscribedWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TelegramUnsubscribedWebhookData} and sets the default values.
     */
    public TelegramUnsubscribedWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TelegramUnsubscribedWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static TelegramUnsubscribedWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TelegramUnsubscribedWebhookData();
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
     * Gets the automationId property value. The automationId property
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getAutomationId() {
        return this.backingStore.get("automationId");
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
     * Gets the broadcastId property value. The broadcastId property
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getBroadcastId() {
        return this.backingStore.get("broadcastId");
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
     * @return a {@link TelegramUnsubscribedWebhookDataEmail}
     */
    @jakarta.annotation.Nullable
    public TelegramUnsubscribedWebhookDataEmail getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("broadcastId", (n) -> { this.setBroadcastId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getStringValue()); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(TelegramUnsubscribedWebhookDataEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("scope", (n) -> { this.setScope(n.getObjectValue(TelegramOptOutWebhookScope::createFromDiscriminatorValue)); });
        deserializerMap.put("via", (n) -> { this.setVia(n.getEnumValue(OptOutVia::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the integrationId property value. The integrationId property
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getIntegrationId() {
        return this.backingStore.get("integrationId");
    }
    /**
     * Gets the scope property value. The Sending source the Telegram user left. Chat and provider stops cover everything.
     * @return a {@link TelegramOptOutWebhookScope}
     */
    @jakarta.annotation.Nullable
    public TelegramOptOutWebhookScope getScope() {
        return this.backingStore.get("scope");
    }
    /**
     * Gets the via property value. How a person stopped on a Channel (ADR 0077, ADR 0213): a STOP keyword or `/stop` (keyword), a message&apos;s unsubscribe button (button) or link, on email the page that link leads to (link), a mailbox provider&apos;s one-click request on an email&apos;s `List-Unsubscribe` link (one_click), a blocked bot (block), a send the provider refused because the person had stopped at the provider (refused_send), an opt-out recorded by hand in the app or by an Agent connection, which reached the Workspace by another route (manual), one recorded through the external API by an API token (api), the one opt-out the customer&apos;s server lifts (ADR 0270), one brought by an import from another platform (imported), one carried from the Contact&apos;s previous email or phone when it changed (address_change), or one a Rule&apos;s Action or an Automation&apos;s Step recorded (action, ADR 0277)
     * @return a {@link OptOutVia}
     */
    @jakarta.annotation.Nullable
    public OptOutVia getVia() {
        return this.backingStore.get("via");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("automationId", this.getAutomationId());
        writer.writeObjectValue("broadcastId", this.getBroadcastId());
        writer.writeStringValue("contactId", this.getContactId());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeObjectValue("integrationId", this.getIntegrationId());
        writer.writeObjectValue("scope", this.getScope());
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
     * Sets the automationId property value. The automationId property
     * @param value Value to set for the automationId property.
     */
    public void setAutomationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("automationId", value);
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
     * Sets the broadcastId property value. The broadcastId property
     * @param value Value to set for the broadcastId property.
     */
    public void setBroadcastId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("broadcastId", value);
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
    public void setEmail(@jakarta.annotation.Nullable final TelegramUnsubscribedWebhookDataEmail value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the integrationId property value. The integrationId property
     * @param value Value to set for the integrationId property.
     */
    public void setIntegrationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("integrationId", value);
    }
    /**
     * Sets the scope property value. The Sending source the Telegram user left. Chat and provider stops cover everything.
     * @param value Value to set for the scope property.
     */
    public void setScope(@jakarta.annotation.Nullable final TelegramOptOutWebhookScope value) {
        this.backingStore.set("scope", value);
    }
    /**
     * Sets the via property value. How a person stopped on a Channel (ADR 0077, ADR 0213): a STOP keyword or `/stop` (keyword), a message&apos;s unsubscribe button (button) or link, on email the page that link leads to (link), a mailbox provider&apos;s one-click request on an email&apos;s `List-Unsubscribe` link (one_click), a blocked bot (block), a send the provider refused because the person had stopped at the provider (refused_send), an opt-out recorded by hand in the app or by an Agent connection, which reached the Workspace by another route (manual), one recorded through the external API by an API token (api), the one opt-out the customer&apos;s server lifts (ADR 0270), one brought by an import from another platform (imported), one carried from the Contact&apos;s previous email or phone when it changed (address_change), or one a Rule&apos;s Action or an Automation&apos;s Step recorded (action, ADR 0277)
     * @param value Value to set for the via property.
     */
    public void setVia(@jakarta.annotation.Nullable final OptOutVia value) {
        this.backingStore.set("via", value);
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link TelegramUnsubscribedWebhookDataEmailMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class TelegramUnsubscribedWebhookDataEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link TelegramUnsubscribedWebhookDataEmail} and sets the default values.
         */
        public TelegramUnsubscribedWebhookDataEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link TelegramUnsubscribedWebhookDataEmail}
         */
        @jakarta.annotation.Nonnull
        public static TelegramUnsubscribedWebhookDataEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final TelegramUnsubscribedWebhookDataEmail result = new TelegramUnsubscribedWebhookDataEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setTelegramUnsubscribedWebhookDataEmailMember1(new TelegramUnsubscribedWebhookDataEmailMember1());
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
            if (this.getTelegramUnsubscribedWebhookDataEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getTelegramUnsubscribedWebhookDataEmailMember1());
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
         * Gets the TelegramUnsubscribedWebhookData_emailMember1 property value. Composed type representation for type {@link TelegramUnsubscribedWebhookDataEmailMember1}
         * @return a {@link TelegramUnsubscribedWebhookDataEmailMember1}
         */
        @jakarta.annotation.Nullable
        public TelegramUnsubscribedWebhookDataEmailMember1 getTelegramUnsubscribedWebhookDataEmailMember1() {
            return this.backingStore.get("telegramUnsubscribedWebhookDataEmailMember1");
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
                writer.writeObjectValue(null, this.getTelegramUnsubscribedWebhookDataEmailMember1());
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
         * Sets the TelegramUnsubscribedWebhookData_emailMember1 property value. Composed type representation for type {@link TelegramUnsubscribedWebhookDataEmailMember1}
         * @param value Value to set for the TelegramUnsubscribedWebhookData_emailMember1 property.
         */
        public void setTelegramUnsubscribedWebhookDataEmailMember1(@jakarta.annotation.Nullable final TelegramUnsubscribedWebhookDataEmailMember1 value) {
            this.backingStore.set("telegramUnsubscribedWebhookDataEmailMember1", value);
        }
    }
}
