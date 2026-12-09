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
 * The style of an email message as a request writes it: a model of its own beside MessageStyle,which a response gives (ADR 0148)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class MessageStyleInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link MessageStyleInput} and sets the default values.
     */
    public MessageStyleInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link MessageStyleInput}
     */
    @jakarta.annotation.Nonnull
    public static MessageStyleInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new MessageStyleInput();
    }
    /**
     * Gets the accentColor property value. Color of buttons and links, `#rrggbb`
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAccentColor() {
        return this.backingStore.get("accentColor");
    }
    /**
     * Gets the backgroundColor property value. Color behind the message, `#rrggbb`
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBackgroundColor() {
        return this.backingStore.get("backgroundColor");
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
     * Gets the bodyFont property value. Font of body text: a CSS font-family list of web-safe families
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBodyFont() {
        return this.backingStore.get("bodyFont");
    }
    /**
     * Gets the buttonRadius property value. Corner radius of a button in pixels, 0 to 32
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getButtonRadius() {
        return this.backingStore.get("buttonRadius");
    }
    /**
     * Gets the buttonTextColor property value. Color of the text on a button, `#rrggbb`
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getButtonTextColor() {
        return this.backingStore.get("buttonTextColor");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("accentColor", (n) -> { this.setAccentColor(n.getStringValue()); });
        deserializerMap.put("backgroundColor", (n) -> { this.setBackgroundColor(n.getStringValue()); });
        deserializerMap.put("bodyFont", (n) -> { this.setBodyFont(n.getStringValue()); });
        deserializerMap.put("buttonRadius", (n) -> { this.setButtonRadius(n.getIntegerValue()); });
        deserializerMap.put("buttonTextColor", (n) -> { this.setButtonTextColor(n.getStringValue()); });
        deserializerMap.put("headingFont", (n) -> { this.setHeadingFont(n.getStringValue()); });
        deserializerMap.put("textColor", (n) -> { this.setTextColor(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the headingFont property value. Font of headings: a CSS font-family list of web-safe families
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getHeadingFont() {
        return this.backingStore.get("headingFont");
    }
    /**
     * Gets the textColor property value. Color of text, `#rrggbb`
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTextColor() {
        return this.backingStore.get("textColor");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("accentColor", this.getAccentColor());
        writer.writeStringValue("backgroundColor", this.getBackgroundColor());
        writer.writeStringValue("bodyFont", this.getBodyFont());
        writer.writeIntegerValue("buttonRadius", this.getButtonRadius());
        writer.writeStringValue("buttonTextColor", this.getButtonTextColor());
        writer.writeStringValue("headingFont", this.getHeadingFont());
        writer.writeStringValue("textColor", this.getTextColor());
    }
    /**
     * Sets the accentColor property value. Color of buttons and links, `#rrggbb`
     * @param value Value to set for the accentColor property.
     */
    public void setAccentColor(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("accentColor", value);
    }
    /**
     * Sets the backgroundColor property value. Color behind the message, `#rrggbb`
     * @param value Value to set for the backgroundColor property.
     */
    public void setBackgroundColor(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("backgroundColor", value);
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
     * Sets the bodyFont property value. Font of body text: a CSS font-family list of web-safe families
     * @param value Value to set for the bodyFont property.
     */
    public void setBodyFont(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("bodyFont", value);
    }
    /**
     * Sets the buttonRadius property value. Corner radius of a button in pixels, 0 to 32
     * @param value Value to set for the buttonRadius property.
     */
    public void setButtonRadius(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("buttonRadius", value);
    }
    /**
     * Sets the buttonTextColor property value. Color of the text on a button, `#rrggbb`
     * @param value Value to set for the buttonTextColor property.
     */
    public void setButtonTextColor(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("buttonTextColor", value);
    }
    /**
     * Sets the headingFont property value. Font of headings: a CSS font-family list of web-safe families
     * @param value Value to set for the headingFont property.
     */
    public void setHeadingFont(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("headingFont", value);
    }
    /**
     * Sets the textColor property value. Color of text, `#rrggbb`
     * @param value Value to set for the textColor property.
     */
    public void setTextColor(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("textColor", value);
    }
}
