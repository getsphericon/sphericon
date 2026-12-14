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
 * Request body for creating a template
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateTemplateInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateTemplateInput} and sets the default values.
     */
    public CreateTemplateInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateTemplateInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateTemplateInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateTemplateInput();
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
     * Gets the doc property value. The message&apos;s document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored.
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("doc", (n) -> { this.setDoc(n.getCollectionOfObjectValues(EmailBlock::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("previewText", (n) -> { this.setPreviewText(n.getStringValue()); });
        deserializerMap.put("purpose", (n) -> { this.setPurpose(n.getEnumValue(TemplatePurpose::forValue)); });
        deserializerMap.put("style", (n) -> { this.setStyle(n.getObjectValue(MessageStyleInput::createFromDiscriminatorValue)); });
        deserializerMap.put("subject", (n) -> { this.setSubject(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the name property value. Template name
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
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
     * Gets the purpose property value. What the template is for; it cannot be changed afterwards
     * @return a {@link TemplatePurpose}
     */
    @jakarta.annotation.Nullable
    public TemplatePurpose getPurpose() {
        return this.backingStore.get("purpose");
    }
    /**
     * Gets the style property value. The message&apos;s style; without one the template takes the Workspace&apos;s Brand kit
     * @return a {@link MessageStyleInput}
     */
    @jakarta.annotation.Nullable
    public MessageStyleInput getStyle() {
        return this.backingStore.get("style");
    }
    /**
     * Gets the subject property value. Default subject line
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
        writer.writeCollectionOfObjectValues("doc", this.getDoc());
        writer.writeStringValue("name", this.getName());
        writer.writeStringValue("previewText", this.getPreviewText());
        writer.writeEnumValue("purpose", this.getPurpose());
        writer.writeObjectValue("style", this.getStyle());
        writer.writeStringValue("subject", this.getSubject());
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
     * Sets the doc property value. The message&apos;s document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored.
     * @param value Value to set for the doc property.
     */
    public void setDoc(@jakarta.annotation.Nullable final java.util.List<EmailBlock> value) {
        this.backingStore.set("doc", value);
    }
    /**
     * Sets the name property value. Template name
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the previewText property value. The line an inbox shows after the subject; empty for none
     * @param value Value to set for the previewText property.
     */
    public void setPreviewText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("previewText", value);
    }
    /**
     * Sets the purpose property value. What the template is for; it cannot be changed afterwards
     * @param value Value to set for the purpose property.
     */
    public void setPurpose(@jakarta.annotation.Nullable final TemplatePurpose value) {
        this.backingStore.set("purpose", value);
    }
    /**
     * Sets the style property value. The message&apos;s style; without one the template takes the Workspace&apos;s Brand kit
     * @param value Value to set for the style property.
     */
    public void setStyle(@jakarta.annotation.Nullable final MessageStyleInput value) {
        this.backingStore.set("style", value);
    }
    /**
     * Sets the subject property value. Default subject line
     * @param value Value to set for the subject property.
     */
    public void setSubject(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subject", value);
    }
}
