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
/**
 * The Workspace&apos;s Brand kit (ADR 0040): its colors, fonts, logo, website, button style and footer (the paragraphs a new message starts with, ADR 0255).It sets the style a message starts with (ADR 0218): a message written without a `style` takesits colors, fonts and button style.Its values are copied into a message when the message is authored, so saving it never changes amessage already written. A Workspace that has not saved one has the defaults and `saved` false.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BrandKitResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BrandKitResource} and sets the default values.
     */
    public BrandKitResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BrandKitResource}
     */
    @jakarta.annotation.Nonnull
    public static BrandKitResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new BrandKitResource();
    }
    /**
     * Gets the accentColor property value. Brand color of buttons and links, `#rrggbb`
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAccentColor() {
        return this.backingStore.get("accentColor");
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
     * Gets the backgroundColor property value. Color of the message background, `#rrggbb`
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
     * Gets the defaultFooter property value. The default footer, in the Instance&apos;s language: what `footer` is while none is set, and what a save restores it to
     * @return a {@link java.util.List<EmailBlock>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<EmailBlock> getDefaultFooter() {
        return this.backingStore.get("defaultFooter");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(15);
        deserializerMap.put("accentColor", (n) -> { this.setAccentColor(n.getStringValue()); });
        deserializerMap.put("backgroundColor", (n) -> { this.setBackgroundColor(n.getStringValue()); });
        deserializerMap.put("bodyFont", (n) -> { this.setBodyFont(n.getStringValue()); });
        deserializerMap.put("buttonRadius", (n) -> { this.setButtonRadius(n.getIntegerValue()); });
        deserializerMap.put("buttonTextColor", (n) -> { this.setButtonTextColor(n.getStringValue()); });
        deserializerMap.put("defaultFooter", (n) -> { this.setDefaultFooter(n.getCollectionOfObjectValues(EmailBlock::createFromDiscriminatorValue)); });
        deserializerMap.put("footer", (n) -> { this.setFooter(n.getCollectionOfObjectValues(EmailBlock::createFromDiscriminatorValue)); });
        deserializerMap.put("footerWarnings", (n) -> { this.setFooterWarnings(n.getCollectionOfObjectValues(LintFinding::createFromDiscriminatorValue)); });
        deserializerMap.put("headingFont", (n) -> { this.setHeadingFont(n.getStringValue()); });
        deserializerMap.put("logoUrl", (n) -> { this.setLogoUrl(n.getStringValue()); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("saved", (n) -> { this.setSaved(n.getBooleanValue()); });
        deserializerMap.put("textColor", (n) -> { this.setTextColor(n.getStringValue()); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("websiteUrl", (n) -> { this.setWebsiteUrl(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the footer property value. The footer a new message and a new marketing Template start with (ADR 0255): paragraphs of Email blocks, as a message&apos;s `doc`, carrying `{{ unsubscribe_url }}` and the Postal address, `{{ postal_address }}` in its country&apos;s layout or `{{ postal_address_line }}` on one line, as variables. The default footer while the Workspace has set none
     * @return a {@link java.util.List<EmailBlock>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<EmailBlock> getFooter() {
        return this.backingStore.get("footer");
    }
    /**
     * Gets the footerWarnings property value. The lint&apos;s warnings over the footer (ADR 0255): the tag it lacks, which the send would add to a message that starts from it. Never blocks a save
     * @return a {@link java.util.List<LintFinding>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<LintFinding> getFooterWarnings() {
        return this.backingStore.get("footerWarnings");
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
     * Gets the logoUrl property value. Address (http or https) of the logo image; empty for none
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getLogoUrl() {
        return this.backingStore.get("logoUrl");
    }
    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119): a save names it. A Brand kit not saved yet is revision 1
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
    }
    /**
     * Gets the saved property value. False until the Brand kit is first saved; the values are then the defaults
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getSaved() {
        return this.backingStore.get("saved");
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
     * Gets the updatedAt property value. When the Brand kit was last saved; null while it is not saved
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getUpdatedAt() {
        return this.backingStore.get("updatedAt");
    }
    /**
     * Gets the websiteUrl property value. Address (https) of the business&apos;s website, where the starter Templates&apos; buttons link; empty for none. Link a message there rather than to a placeholder
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getWebsiteUrl() {
        return this.backingStore.get("websiteUrl");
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
        writer.writeCollectionOfObjectValues("defaultFooter", this.getDefaultFooter());
        writer.writeCollectionOfObjectValues("footer", this.getFooter());
        writer.writeCollectionOfObjectValues("footerWarnings", this.getFooterWarnings());
        writer.writeStringValue("headingFont", this.getHeadingFont());
        writer.writeStringValue("logoUrl", this.getLogoUrl());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeBooleanValue("saved", this.getSaved());
        writer.writeStringValue("textColor", this.getTextColor());
        writer.writeObjectValue("updatedAt", this.getUpdatedAt());
        writer.writeStringValue("websiteUrl", this.getWebsiteUrl());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the accentColor property value. Brand color of buttons and links, `#rrggbb`
     * @param value Value to set for the accentColor property.
     */
    public void setAccentColor(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("accentColor", value);
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the backgroundColor property value. Color of the message background, `#rrggbb`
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
     * Sets the defaultFooter property value. The default footer, in the Instance&apos;s language: what `footer` is while none is set, and what a save restores it to
     * @param value Value to set for the defaultFooter property.
     */
    public void setDefaultFooter(@jakarta.annotation.Nullable final java.util.List<EmailBlock> value) {
        this.backingStore.set("defaultFooter", value);
    }
    /**
     * Sets the footer property value. The footer a new message and a new marketing Template start with (ADR 0255): paragraphs of Email blocks, as a message&apos;s `doc`, carrying `{{ unsubscribe_url }}` and the Postal address, `{{ postal_address }}` in its country&apos;s layout or `{{ postal_address_line }}` on one line, as variables. The default footer while the Workspace has set none
     * @param value Value to set for the footer property.
     */
    public void setFooter(@jakarta.annotation.Nullable final java.util.List<EmailBlock> value) {
        this.backingStore.set("footer", value);
    }
    /**
     * Sets the footerWarnings property value. The lint&apos;s warnings over the footer (ADR 0255): the tag it lacks, which the send would add to a message that starts from it. Never blocks a save
     * @param value Value to set for the footerWarnings property.
     */
    public void setFooterWarnings(@jakarta.annotation.Nullable final java.util.List<LintFinding> value) {
        this.backingStore.set("footerWarnings", value);
    }
    /**
     * Sets the headingFont property value. Font of headings: a CSS font-family list of web-safe families
     * @param value Value to set for the headingFont property.
     */
    public void setHeadingFont(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("headingFont", value);
    }
    /**
     * Sets the logoUrl property value. Address (http or https) of the logo image; empty for none
     * @param value Value to set for the logoUrl property.
     */
    public void setLogoUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("logoUrl", value);
    }
    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119): a save names it. A Brand kit not saved yet is revision 1
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the saved property value. False until the Brand kit is first saved; the values are then the defaults
     * @param value Value to set for the saved property.
     */
    public void setSaved(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("saved", value);
    }
    /**
     * Sets the textColor property value. Color of text, `#rrggbb`
     * @param value Value to set for the textColor property.
     */
    public void setTextColor(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("textColor", value);
    }
    /**
     * Sets the updatedAt property value. When the Brand kit was last saved; null while it is not saved
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("updatedAt", value);
    }
    /**
     * Sets the websiteUrl property value. Address (https) of the business&apos;s website, where the starter Templates&apos; buttons link; empty for none. Link a message there rather than to a placeholder
     * @param value Value to set for the websiteUrl property.
     */
    public void setWebsiteUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("websiteUrl", value);
    }
}
