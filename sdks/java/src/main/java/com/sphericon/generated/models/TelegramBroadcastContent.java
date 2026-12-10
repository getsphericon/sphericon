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
 * Telegram&apos;s content of a Broadcast as stored
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TelegramBroadcastContent implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TelegramBroadcastContent} and sets the default values.
     */
    public TelegramBroadcastContent() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TelegramBroadcastContent}
     */
    @jakarta.annotation.Nonnull
    public static TelegramBroadcastContent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TelegramBroadcastContent();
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
     * Gets the buttons property value. The link buttons under the message, one per row, in order
     * @return a {@link java.util.List<TelegramButton>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<TelegramButton> getButtons() {
        return this.backingStore.get("buttons");
    }
    /**
     * Gets the channel property value. The Channel the content is for
     * @return a {@link TelegramBroadcastContentChannel}
     */
    @jakarta.annotation.Nullable
    public TelegramBroadcastContentChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("buttons", (n) -> { this.setButtons(n.getCollectionOfObjectValues(TelegramButton::createFromDiscriminatorValue)); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(TelegramBroadcastContentChannel::forValue)); });
        deserializerMap.put("imageUrl", (n) -> { this.setImageUrl(n.getObjectValue(TelegramBroadcastContentImageUrl::createFromDiscriminatorValue)); });
        deserializerMap.put("linkPreview", (n) -> { this.setLinkPreview(n.getBooleanValue()); });
        deserializerMap.put("text", (n) -> { this.setText(n.getStringValue()); });
        deserializerMap.put("unsubscribeButton", (n) -> { this.setUnsubscribeButton(n.getObjectValue(TelegramBroadcastContentUnsubscribeButton::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the imageUrl property value. The https image sent with the message, its caption being the text; null for a text message
     * @return a {@link TelegramBroadcastContentImageUrl}
     */
    @jakarta.annotation.Nullable
    public TelegramBroadcastContentImageUrl getImageUrl() {
        return this.backingStore.get("imageUrl");
    }
    /**
     * Gets the linkPreview property value. Whether a link in the text unfolds a preview
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getLinkPreview() {
        return this.backingStore.get("linkPreview");
    }
    /**
     * Gets the text property value. The message text in Telegram&apos;s HTML subset, with Liquid merge tags
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getText() {
        return this.backingStore.get("text");
    }
    /**
     * Gets the unsubscribeButton property value. The label of the unsubscribe button under the message; null for none
     * @return a {@link TelegramBroadcastContentUnsubscribeButton}
     */
    @jakarta.annotation.Nullable
    public TelegramBroadcastContentUnsubscribeButton getUnsubscribeButton() {
        return this.backingStore.get("unsubscribeButton");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("buttons", this.getButtons());
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("imageUrl", this.getImageUrl());
        writer.writeBooleanValue("linkPreview", this.getLinkPreview());
        writer.writeStringValue("text", this.getText());
        writer.writeObjectValue("unsubscribeButton", this.getUnsubscribeButton());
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
     * Sets the buttons property value. The link buttons under the message, one per row, in order
     * @param value Value to set for the buttons property.
     */
    public void setButtons(@jakarta.annotation.Nullable final java.util.List<TelegramButton> value) {
        this.backingStore.set("buttons", value);
    }
    /**
     * Sets the channel property value. The Channel the content is for
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final TelegramBroadcastContentChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the imageUrl property value. The https image sent with the message, its caption being the text; null for a text message
     * @param value Value to set for the imageUrl property.
     */
    public void setImageUrl(@jakarta.annotation.Nullable final TelegramBroadcastContentImageUrl value) {
        this.backingStore.set("imageUrl", value);
    }
    /**
     * Sets the linkPreview property value. Whether a link in the text unfolds a preview
     * @param value Value to set for the linkPreview property.
     */
    public void setLinkPreview(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("linkPreview", value);
    }
    /**
     * Sets the text property value. The message text in Telegram&apos;s HTML subset, with Liquid merge tags
     * @param value Value to set for the text property.
     */
    public void setText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("text", value);
    }
    /**
     * Sets the unsubscribeButton property value. The label of the unsubscribe button under the message; null for none
     * @param value Value to set for the unsubscribeButton property.
     */
    public void setUnsubscribeButton(@jakarta.annotation.Nullable final TelegramBroadcastContentUnsubscribeButton value) {
        this.backingStore.set("unsubscribeButton", value);
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link TelegramBroadcastContentImageUrlMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class TelegramBroadcastContentImageUrl implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link TelegramBroadcastContentImageUrl} and sets the default values.
         */
        public TelegramBroadcastContentImageUrl() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link TelegramBroadcastContentImageUrl}
         */
        @jakarta.annotation.Nonnull
        public static TelegramBroadcastContentImageUrl createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final TelegramBroadcastContentImageUrl result = new TelegramBroadcastContentImageUrl();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setTelegramBroadcastContentImageUrlMember1(new TelegramBroadcastContentImageUrlMember1());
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
            if (this.getTelegramBroadcastContentImageUrlMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getTelegramBroadcastContentImageUrlMember1());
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
         * Gets the TelegramBroadcastContent_imageUrlMember1 property value. Composed type representation for type {@link TelegramBroadcastContentImageUrlMember1}
         * @return a {@link TelegramBroadcastContentImageUrlMember1}
         */
        @jakarta.annotation.Nullable
        public TelegramBroadcastContentImageUrlMember1 getTelegramBroadcastContentImageUrlMember1() {
            return this.backingStore.get("telegramBroadcastContentImageUrlMember1");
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
                writer.writeObjectValue(null, this.getTelegramBroadcastContentImageUrlMember1());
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
         * Sets the TelegramBroadcastContent_imageUrlMember1 property value. Composed type representation for type {@link TelegramBroadcastContentImageUrlMember1}
         * @param value Value to set for the TelegramBroadcastContent_imageUrlMember1 property.
         */
        public void setTelegramBroadcastContentImageUrlMember1(@jakarta.annotation.Nullable final TelegramBroadcastContentImageUrlMember1 value) {
            this.backingStore.set("telegramBroadcastContentImageUrlMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link TelegramBroadcastContentUnsubscribeButtonMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class TelegramBroadcastContentUnsubscribeButton implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link TelegramBroadcastContentUnsubscribeButton} and sets the default values.
         */
        public TelegramBroadcastContentUnsubscribeButton() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link TelegramBroadcastContentUnsubscribeButton}
         */
        @jakarta.annotation.Nonnull
        public static TelegramBroadcastContentUnsubscribeButton createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final TelegramBroadcastContentUnsubscribeButton result = new TelegramBroadcastContentUnsubscribeButton();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setTelegramBroadcastContentUnsubscribeButtonMember1(new TelegramBroadcastContentUnsubscribeButtonMember1());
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
            if (this.getTelegramBroadcastContentUnsubscribeButtonMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getTelegramBroadcastContentUnsubscribeButtonMember1());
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
         * Gets the TelegramBroadcastContent_unsubscribeButtonMember1 property value. Composed type representation for type {@link TelegramBroadcastContentUnsubscribeButtonMember1}
         * @return a {@link TelegramBroadcastContentUnsubscribeButtonMember1}
         */
        @jakarta.annotation.Nullable
        public TelegramBroadcastContentUnsubscribeButtonMember1 getTelegramBroadcastContentUnsubscribeButtonMember1() {
            return this.backingStore.get("telegramBroadcastContentUnsubscribeButtonMember1");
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
                writer.writeObjectValue(null, this.getTelegramBroadcastContentUnsubscribeButtonMember1());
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
         * Sets the TelegramBroadcastContent_unsubscribeButtonMember1 property value. Composed type representation for type {@link TelegramBroadcastContentUnsubscribeButtonMember1}
         * @param value Value to set for the TelegramBroadcastContent_unsubscribeButtonMember1 property.
         */
        public void setTelegramBroadcastContentUnsubscribeButtonMember1(@jakarta.annotation.Nullable final TelegramBroadcastContentUnsubscribeButtonMember1 value) {
            this.backingStore.set("telegramBroadcastContentUnsubscribeButtonMember1", value);
        }
    }
}
