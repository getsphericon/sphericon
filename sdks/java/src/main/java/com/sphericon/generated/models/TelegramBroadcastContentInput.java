package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Telegram&apos;s content of a Broadcast (ADR 0078), the same Message content as a Telegram step. Oncreate an omitted field takes its default (an empty text, no image, no buttons, the link previewon, no unsubscribe button); on update an omitted field keeps its value.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TelegramBroadcastContentInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TelegramBroadcastContentInput} and sets the default values.
     */
    public TelegramBroadcastContentInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TelegramBroadcastContentInput}
     */
    @jakarta.annotation.Nonnull
    public static TelegramBroadcastContentInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TelegramBroadcastContentInput();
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
     * Gets the buttons property value. Up to 8 link buttons under the message, one per row, in order. An empty list removes them.
     * @return a {@link java.util.List<TelegramButtonInput>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<TelegramButtonInput> getButtons() {
        return this.backingStore.get("buttons");
    }
    /**
     * Gets the channel property value. The Channel the content is for: the Broadcast&apos;s own, which an update cannot change
     * @return a {@link TelegramBroadcastContentInputChannel}
     */
    @jakarta.annotation.Nullable
    public TelegramBroadcastContentInputChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("buttons", (n) -> { this.setButtons(n.getCollectionOfObjectValues(TelegramButtonInput::createFromDiscriminatorValue)); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(TelegramBroadcastContentInputChannel::forValue)); });
        deserializerMap.put("imageUrl", (n) -> { this.setImageUrl(n.getStringValue()); });
        deserializerMap.put("linkPreview", (n) -> { this.setLinkPreview(n.getBooleanValue()); });
        deserializerMap.put("text", (n) -> { this.setText(n.getStringValue()); });
        deserializerMap.put("unsubscribeButton", (n) -> { this.setUnsubscribeButton(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the imageUrl property value. An https image sent with the message; the text becomes its caption, of at most 1024 characters as written. An empty string removes the image.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getImageUrl() {
        return this.backingStore.get("imageUrl");
    }
    /**
     * Gets the linkPreview property value. Whether a link in the text unfolds a preview. On when omitted; no effect with an image.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getLinkPreview() {
        return this.backingStore.get("linkPreview");
    }
    /**
     * Gets the text property value. The message text in Telegram&apos;s HTML subset (b, i, u, s, a, code, pre, tg-spoiler, blockquote) with Liquid merge tags, at most 4096 characters as written (Schedule refuses a longer one). Nothing is appended to it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getText() {
        return this.backingStore.get("text");
    }
    /**
     * Gets the unsubscribeButton property value. The label of an unsubscribe button under the message, up to 64 characters. Pressing it is the person&apos;s Channel-wide Telegram opt-out. An empty string removes the button.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getUnsubscribeButton() {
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
        writer.writeStringValue("imageUrl", this.getImageUrl());
        writer.writeBooleanValue("linkPreview", this.getLinkPreview());
        writer.writeStringValue("text", this.getText());
        writer.writeStringValue("unsubscribeButton", this.getUnsubscribeButton());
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
     * Sets the buttons property value. Up to 8 link buttons under the message, one per row, in order. An empty list removes them.
     * @param value Value to set for the buttons property.
     */
    public void setButtons(@jakarta.annotation.Nullable final java.util.List<TelegramButtonInput> value) {
        this.backingStore.set("buttons", value);
    }
    /**
     * Sets the channel property value. The Channel the content is for: the Broadcast&apos;s own, which an update cannot change
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final TelegramBroadcastContentInputChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the imageUrl property value. An https image sent with the message; the text becomes its caption, of at most 1024 characters as written. An empty string removes the image.
     * @param value Value to set for the imageUrl property.
     */
    public void setImageUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("imageUrl", value);
    }
    /**
     * Sets the linkPreview property value. Whether a link in the text unfolds a preview. On when omitted; no effect with an image.
     * @param value Value to set for the linkPreview property.
     */
    public void setLinkPreview(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("linkPreview", value);
    }
    /**
     * Sets the text property value. The message text in Telegram&apos;s HTML subset (b, i, u, s, a, code, pre, tg-spoiler, blockquote) with Liquid merge tags, at most 4096 characters as written (Schedule refuses a longer one). Nothing is appended to it.
     * @param value Value to set for the text property.
     */
    public void setText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("text", value);
    }
    /**
     * Sets the unsubscribeButton property value. The label of an unsubscribe button under the message, up to 64 characters. Pressing it is the person&apos;s Channel-wide Telegram opt-out. An empty string removes the button.
     * @param value Value to set for the unsubscribeButton property.
     */
    public void setUnsubscribeButton(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("unsubscribeButton", value);
    }
}
