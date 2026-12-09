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
 * The message to lint
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class LintEmailInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link LintEmailInput} and sets the default values.
     */
    public LintEmailInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link LintEmailInput}
     */
    @jakarta.annotation.Nonnull
    public static LintEmailInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new LintEmailInput();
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
     * Gets the doc property value. The email&apos;s document: BlockNote&apos;s `Block[]` restricted to the Email blocks, as the JSONSchema `email_schema` returns describes it. It is checked and rendered to HTML with the styleand the preview text as a save would, then linted. A document or a style that cannot berendered is an error finding with the reason.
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("doc", (n) -> { this.setDoc(n.getCollectionOfObjectValues(EmailBlock::createFromDiscriminatorValue)); });
        deserializerMap.put("fromEmail", (n) -> { this.setFromEmail(n.getStringValue()); });
        deserializerMap.put("previewText", (n) -> { this.setPreviewText(n.getStringValue()); });
        deserializerMap.put("style", (n) -> { this.setStyle(n.getObjectValue(MessageStyleInput::createFromDiscriminatorValue)); });
        deserializerMap.put("subject", (n) -> { this.setSubject(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the fromEmail property value. The sender email address the message goes out with (a Broadcast&apos;s `fromEmail`, else itsintegration&apos;s), checked as a sender: a no-reply address is a warning. Leave it out for aTemplate, whose sender is chosen when it is sent.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFromEmail() {
        return this.backingStore.get("fromEmail");
    }
    /**
     * Gets the previewText property value. The preview text: the line an inbox shows after the subject, with Liquid merge tags. The bodycarries it as its first, hidden element, which the lint reads as the preheader
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPreviewText() {
        return this.backingStore.get("previewText");
    }
    /**
     * Gets the style property value. The message&apos;s style. Left out, the Workspace&apos;s Brand kit&apos;s: what a save without one takes
     * @return a {@link MessageStyleInput}
     */
    @jakarta.annotation.Nullable
    public MessageStyleInput getStyle() {
        return this.backingStore.get("style");
    }
    /**
     * Gets the subject property value. Subject line, with Liquid merge tags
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
        writer.writeStringValue("fromEmail", this.getFromEmail());
        writer.writeStringValue("previewText", this.getPreviewText());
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
     * Sets the doc property value. The email&apos;s document: BlockNote&apos;s `Block[]` restricted to the Email blocks, as the JSONSchema `email_schema` returns describes it. It is checked and rendered to HTML with the styleand the preview text as a save would, then linted. A document or a style that cannot berendered is an error finding with the reason.
     * @param value Value to set for the doc property.
     */
    public void setDoc(@jakarta.annotation.Nullable final java.util.List<EmailBlock> value) {
        this.backingStore.set("doc", value);
    }
    /**
     * Sets the fromEmail property value. The sender email address the message goes out with (a Broadcast&apos;s `fromEmail`, else itsintegration&apos;s), checked as a sender: a no-reply address is a warning. Leave it out for aTemplate, whose sender is chosen when it is sent.
     * @param value Value to set for the fromEmail property.
     */
    public void setFromEmail(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("fromEmail", value);
    }
    /**
     * Sets the previewText property value. The preview text: the line an inbox shows after the subject, with Liquid merge tags. The bodycarries it as its first, hidden element, which the lint reads as the preheader
     * @param value Value to set for the previewText property.
     */
    public void setPreviewText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("previewText", value);
    }
    /**
     * Sets the style property value. The message&apos;s style. Left out, the Workspace&apos;s Brand kit&apos;s: what a save without one takes
     * @param value Value to set for the style property.
     */
    public void setStyle(@jakarta.annotation.Nullable final MessageStyleInput value) {
        this.backingStore.set("style", value);
    }
    /**
     * Sets the subject property value. Subject line, with Liquid merge tags
     * @param value Value to set for the subject property.
     */
    public void setSubject(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subject", value);
    }
}
