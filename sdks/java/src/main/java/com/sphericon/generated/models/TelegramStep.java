package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
import java.util.UUID;
/**
 * A Step that sends a Telegram message through the Integration it names
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TelegramStep implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TelegramStep} and sets the default values.
     */
    public TelegramStep() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TelegramStep}
     */
    @jakarta.annotation.Nonnull
    public static TelegramStep createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TelegramStep();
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("buttons", (n) -> { this.setButtons(n.getCollectionOfObjectValues(TelegramButton::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("imageUrl", (n) -> { this.setImageUrl(n.getStringValue()); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("linkPreview", (n) -> { this.setLinkPreview(n.getBooleanValue()); });
        deserializerMap.put("text", (n) -> { this.setText(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(TelegramStepType::forValue)); });
        deserializerMap.put("unsubscribeButton", (n) -> { this.setUnsubscribeButton(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The Step&apos;s id
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the imageUrl property value. The https image sent with the message; empty for a text message
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getImageUrl() {
        return this.backingStore.get("imageUrl");
    }
    /**
     * Gets the integrationId property value. The Integration the Step sends through, of the Telegram Channel; null is the Channel&apos;s default
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getIntegrationId() {
        return this.backingStore.get("integrationId");
    }
    /**
     * Gets the linkPreview property value. Whether a link in the text unfolds a preview; no effect with an image
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getLinkPreview() {
        return this.backingStore.get("linkPreview");
    }
    /**
     * Gets the text property value. The message: Telegram&apos;s HTML subset (b, strong, i, em, u, ins, s, strike, del, a with an http(s) href, code, pre, tg-spoiler, blockquote) with Liquid merge tags, whose values are escaped. With an image, its caption.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getText() {
        return this.backingStore.get("text");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link TelegramStepType}
     */
    @jakarta.annotation.Nullable
    public TelegramStepType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the unsubscribeButton property value. The label of an unsubscribe button under the message; empty for none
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
        writer.writeUUIDValue("id", this.getId());
        writer.writeStringValue("imageUrl", this.getImageUrl());
        writer.writeObjectValue("integrationId", this.getIntegrationId());
        writer.writeBooleanValue("linkPreview", this.getLinkPreview());
        writer.writeStringValue("text", this.getText());
        writer.writeEnumValue("type", this.getType());
        writer.writeStringValue("unsubscribeButton", this.getUnsubscribeButton());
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
     * Sets the id property value. The Step&apos;s id
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the imageUrl property value. The https image sent with the message; empty for a text message
     * @param value Value to set for the imageUrl property.
     */
    public void setImageUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("imageUrl", value);
    }
    /**
     * Sets the integrationId property value. The Integration the Step sends through, of the Telegram Channel; null is the Channel&apos;s default
     * @param value Value to set for the integrationId property.
     */
    public void setIntegrationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("integrationId", value);
    }
    /**
     * Sets the linkPreview property value. Whether a link in the text unfolds a preview; no effect with an image
     * @param value Value to set for the linkPreview property.
     */
    public void setLinkPreview(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("linkPreview", value);
    }
    /**
     * Sets the text property value. The message: Telegram&apos;s HTML subset (b, strong, i, em, u, ins, s, strike, del, a with an http(s) href, code, pre, tg-spoiler, blockquote) with Liquid merge tags, whose values are escaped. With an image, its caption.
     * @param value Value to set for the text property.
     */
    public void setText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("text", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final TelegramStepType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the unsubscribeButton property value. The label of an unsubscribe button under the message; empty for none
     * @param value Value to set for the unsubscribeButton property.
     */
    public void setUnsubscribeButton(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("unsubscribeButton", value);
    }
}
