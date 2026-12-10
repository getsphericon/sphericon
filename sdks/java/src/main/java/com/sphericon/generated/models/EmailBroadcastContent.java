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
 * Email&apos;s content of a Broadcast as stored
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EmailBroadcastContent implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EmailBroadcastContent} and sets the default values.
     */
    public EmailBroadcastContent() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EmailBroadcastContent}
     */
    @jakarta.annotation.Nonnull
    public static EmailBroadcastContent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EmailBroadcastContent();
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
     * Gets the body property value. HTML body with Liquid merge tags: the server&apos;s render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBody() {
        return this.backingStore.get("body");
    }
    /**
     * Gets the channel property value. The Channel the content is for
     * @return a {@link EmailBroadcastContentChannel}
     */
    @jakarta.annotation.Nullable
    public EmailBroadcastContentChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the doc property value. The message&apos;s document of Email blocks the body is rendered from (ADR 0218); null while nothing is written
     * @return a {@link java.util.List<EmailBlock>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<EmailBlock> getDoc() {
        return this.backingStore.get("doc");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("body", (n) -> { this.setBody(n.getStringValue()); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(EmailBroadcastContentChannel::forValue)); });
        deserializerMap.put("doc", (n) -> { this.setDoc(n.getCollectionOfObjectValues(EmailBlock::createFromDiscriminatorValue)); });
        deserializerMap.put("fromEmail", (n) -> { this.setFromEmail(n.getObjectValue(EmailAddress::createFromDiscriminatorValue)); });
        deserializerMap.put("fromName", (n) -> { this.setFromName(n.getObjectValue(EmailBroadcastContentFromName::createFromDiscriminatorValue)); });
        deserializerMap.put("previewText", (n) -> { this.setPreviewText(n.getStringValue()); });
        deserializerMap.put("style", (n) -> { this.setStyle(n.getObjectValue(MessageStyle::createFromDiscriminatorValue)); });
        deserializerMap.put("subject", (n) -> { this.setSubject(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the fromEmail property value. Sender email address (defaults to the integration&apos;s)
     * @return a {@link EmailAddress}
     */
    @jakarta.annotation.Nullable
    public EmailAddress getFromEmail() {
        return this.backingStore.get("fromEmail");
    }
    /**
     * Gets the fromName property value. Sender display name (defaults to the integration&apos;s)
     * @return a {@link EmailBroadcastContentFromName}
     */
    @jakarta.annotation.Nullable
    public EmailBroadcastContentFromName getFromName() {
        return this.backingStore.get("fromName");
    }
    /**
     * Gets the previewText property value. The line an inbox shows after the subject; empty for none
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPreviewText() {
        return this.backingStore.get("previewText");
    }
    /**
     * Gets the style property value. The message&apos;s style, copied from the Brand kit when the broadcast was made
     * @return a {@link MessageStyle}
     */
    @jakarta.annotation.Nullable
    public MessageStyle getStyle() {
        return this.backingStore.get("style");
    }
    /**
     * Gets the subject property value. Email subject line
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSubject() {
        return this.backingStore.get("subject");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("body", this.getBody());
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeCollectionOfObjectValues("doc", this.getDoc());
        writer.writeObjectValue("fromEmail", this.getFromEmail());
        writer.writeObjectValue("fromName", this.getFromName());
        writer.writeStringValue("previewText", this.getPreviewText());
        writer.writeObjectValue("style", this.getStyle());
        writer.writeStringValue("subject", this.getSubject());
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
     * Sets the body property value. HTML body with Liquid merge tags: the server&apos;s render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null
     * @param value Value to set for the body property.
     */
    public void setBody(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("body", value);
    }
    /**
     * Sets the channel property value. The Channel the content is for
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final EmailBroadcastContentChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the doc property value. The message&apos;s document of Email blocks the body is rendered from (ADR 0218); null while nothing is written
     * @param value Value to set for the doc property.
     */
    public void setDoc(@jakarta.annotation.Nullable final java.util.List<EmailBlock> value) {
        this.backingStore.set("doc", value);
    }
    /**
     * Sets the fromEmail property value. Sender email address (defaults to the integration&apos;s)
     * @param value Value to set for the fromEmail property.
     */
    public void setFromEmail(@jakarta.annotation.Nullable final EmailAddress value) {
        this.backingStore.set("fromEmail", value);
    }
    /**
     * Sets the fromName property value. Sender display name (defaults to the integration&apos;s)
     * @param value Value to set for the fromName property.
     */
    public void setFromName(@jakarta.annotation.Nullable final EmailBroadcastContentFromName value) {
        this.backingStore.set("fromName", value);
    }
    /**
     * Sets the previewText property value. The line an inbox shows after the subject; empty for none
     * @param value Value to set for the previewText property.
     */
    public void setPreviewText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("previewText", value);
    }
    /**
     * Sets the style property value. The message&apos;s style, copied from the Brand kit when the broadcast was made
     * @param value Value to set for the style property.
     */
    public void setStyle(@jakarta.annotation.Nullable final MessageStyle value) {
        this.backingStore.set("style", value);
    }
    /**
     * Sets the subject property value. Email subject line
     * @param value Value to set for the subject property.
     */
    public void setSubject(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subject", value);
    }
    /**
     * Composed type wrapper for classes {@link EmailBroadcastContentFromNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailBroadcastContentFromName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailBroadcastContentFromName} and sets the default values.
         */
        public EmailBroadcastContentFromName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailBroadcastContentFromName}
         */
        @jakarta.annotation.Nonnull
        public static EmailBroadcastContentFromName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailBroadcastContentFromName result = new EmailBroadcastContentFromName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailBroadcastContentFromNameMember1(new EmailBroadcastContentFromNameMember1());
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
         * Gets the EmailBroadcastContent_fromNameMember1 property value. Composed type representation for type {@link EmailBroadcastContentFromNameMember1}
         * @return a {@link EmailBroadcastContentFromNameMember1}
         */
        @jakarta.annotation.Nullable
        public EmailBroadcastContentFromNameMember1 getEmailBroadcastContentFromNameMember1() {
            return this.backingStore.get("emailBroadcastContentFromNameMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailBroadcastContentFromNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailBroadcastContentFromNameMember1());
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
                writer.writeObjectValue(null, this.getEmailBroadcastContentFromNameMember1());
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
         * Sets the EmailBroadcastContent_fromNameMember1 property value. Composed type representation for type {@link EmailBroadcastContentFromNameMember1}
         * @param value Value to set for the EmailBroadcastContent_fromNameMember1 property.
         */
        public void setEmailBroadcastContentFromNameMember1(@jakarta.annotation.Nullable final EmailBroadcastContentFromNameMember1 value) {
            this.backingStore.set("emailBroadcastContentFromNameMember1", value);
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
