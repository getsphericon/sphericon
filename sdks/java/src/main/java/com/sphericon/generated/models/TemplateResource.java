package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Reusable email template
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TemplateResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TemplateResource} and sets the default values.
     */
    public TemplateResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TemplateResource}
     */
    @jakarta.annotation.Nonnull
    public static TemplateResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TemplateResource();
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
     * Gets the authors property value. Every author of a change to the template&apos;s name or content since it was made, earliest first (ADR 0132): a template is never approved, so its authors outlast the Schedules of the broadcasts that copy it
     * @return a {@link java.util.List<Author>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<Author> getAuthors() {
        return this.backingStore.get("authors");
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
     * Gets the createdAt property value. Creation timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(12);
        deserializerMap.put("authors", (n) -> { this.setAuthors(n.getCollectionOfObjectValues(Author::createFromDiscriminatorValue)); });
        deserializerMap.put("body", (n) -> { this.setBody(n.getStringValue()); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("doc", (n) -> { this.setDoc(n.getCollectionOfObjectValues(EmailBlock::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("previewText", (n) -> { this.setPreviewText(n.getStringValue()); });
        deserializerMap.put("purpose", (n) -> { this.setPurpose(n.getEnumValue(TemplatePurpose::forValue)); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("style", (n) -> { this.setStyle(n.getObjectValue(MessageStyle::createFromDiscriminatorValue)); });
        deserializerMap.put("subject", (n) -> { this.setSubject(n.getStringValue()); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. Unique identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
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
     * Gets the purpose property value. What the template is for, fixed when it was created
     * @return a {@link TemplatePurpose}
     */
    @jakarta.annotation.Nullable
    public TemplatePurpose getPurpose() {
        return this.backingStore.get("purpose");
    }
    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer&apos;s `ETag`: an update names it in `If-Match`
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
    }
    /**
     * Gets the style property value. The message&apos;s style, copied from the Brand kit when the template was made
     * @return a {@link MessageStyle}
     */
    @jakarta.annotation.Nullable
    public MessageStyle getStyle() {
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
     * Gets the updatedAt property value. Last update timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getUpdatedAt() {
        return this.backingStore.get("updatedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("authors", this.getAuthors());
        writer.writeStringValue("body", this.getBody());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeCollectionOfObjectValues("doc", this.getDoc());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("name", this.getName());
        writer.writeStringValue("previewText", this.getPreviewText());
        writer.writeEnumValue("purpose", this.getPurpose());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeObjectValue("style", this.getStyle());
        writer.writeStringValue("subject", this.getSubject());
        writer.writeOffsetDateTimeValue("updatedAt", this.getUpdatedAt());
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
     * Sets the authors property value. Every author of a change to the template&apos;s name or content since it was made, earliest first (ADR 0132): a template is never approved, so its authors outlast the Schedules of the broadcasts that copy it
     * @param value Value to set for the authors property.
     */
    public void setAuthors(@jakarta.annotation.Nullable final java.util.List<Author> value) {
        this.backingStore.set("authors", value);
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
     * Sets the createdAt property value. Creation timestamp
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the doc property value. The message&apos;s document of Email blocks the body is rendered from (ADR 0218); null while nothing is written
     * @param value Value to set for the doc property.
     */
    public void setDoc(@jakarta.annotation.Nullable final java.util.List<EmailBlock> value) {
        this.backingStore.set("doc", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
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
     * Sets the purpose property value. What the template is for, fixed when it was created
     * @param value Value to set for the purpose property.
     */
    public void setPurpose(@jakarta.annotation.Nullable final TemplatePurpose value) {
        this.backingStore.set("purpose", value);
    }
    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer&apos;s `ETag`: an update names it in `If-Match`
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the style property value. The message&apos;s style, copied from the Brand kit when the template was made
     * @param value Value to set for the style property.
     */
    public void setStyle(@jakarta.annotation.Nullable final MessageStyle value) {
        this.backingStore.set("style", value);
    }
    /**
     * Sets the subject property value. Default subject line
     * @param value Value to set for the subject property.
     */
    public void setSubject(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subject", value);
    }
    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
}
