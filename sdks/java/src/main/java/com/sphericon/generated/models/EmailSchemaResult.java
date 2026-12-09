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
 * The email&apos;s document and style described to an agent (ADR 0218): what it writes as `doc` and`style`
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EmailSchemaResult implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EmailSchemaResult} and sets the default values.
     */
    public EmailSchemaResult() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EmailSchemaResult}
     */
    @jakarta.annotation.Nonnull
    public static EmailSchemaResult createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EmailSchemaResult();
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
     * Gets the document property value. The JSON Schema (draft 2020-12) of the document: BlockNote&apos;s `Block[]` restricted to theEmail blocks, their props, inline content and styles
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getDocument() {
        return this.backingStore.get("document");
    }
    /**
     * Gets the example property value. A valid document to start from
     * @return a {@link java.util.List<EmailBlock>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<EmailBlock> getExample() {
        return this.backingStore.get("example");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("document", (n) -> { this.setDocument(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("example", (n) -> { this.setExample(n.getCollectionOfObjectValues(EmailBlock::createFromDiscriminatorValue)); });
        deserializerMap.put("rules", (n) -> { this.setRules(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("style", (n) -> { this.setStyle(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the rules property value. What the schemas leave to words: their custom formats (`link-url`, `image-url`,`variable-name`) and the limits of a document
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getRules() {
        return this.backingStore.get("rules");
    }
    /**
     * Gets the style property value. The JSON Schema (draft 2020-12) of the message&apos;s style
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getStyle() {
        return this.backingStore.get("style");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("document", this.getDocument());
        writer.writeCollectionOfObjectValues("example", this.getExample());
        writer.writeCollectionOfPrimitiveValues("rules", this.getRules());
        writer.writeObjectValue("style", this.getStyle());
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
     * Sets the document property value. The JSON Schema (draft 2020-12) of the document: BlockNote&apos;s `Block[]` restricted to theEmail blocks, their props, inline content and styles
     * @param value Value to set for the document property.
     */
    public void setDocument(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("document", value);
    }
    /**
     * Sets the example property value. A valid document to start from
     * @param value Value to set for the example property.
     */
    public void setExample(@jakarta.annotation.Nullable final java.util.List<EmailBlock> value) {
        this.backingStore.set("example", value);
    }
    /**
     * Sets the rules property value. What the schemas leave to words: their custom formats (`link-url`, `image-url`,`variable-name`) and the limits of a document
     * @param value Value to set for the rules property.
     */
    public void setRules(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("rules", value);
    }
    /**
     * Sets the style property value. The JSON Schema (draft 2020-12) of the message&apos;s style
     * @param value Value to set for the style property.
     */
    public void setStyle(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("style", value);
    }
}
