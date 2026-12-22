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
 * The data sent to a receiver of needs_attention.opened or needs_attention.resolved.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AttentionWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AttentionWebhookData} and sets the default values.
     */
    public AttentionWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AttentionWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static AttentionWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AttentionWebhookData();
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
     * Gets the bounces property value. The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, as they stood when the item opened; null on any other item and on needs_attention.resolved.
     * @return a {@link AttentionBounces}
     */
    @jakarta.annotation.Nullable
    public AttentionBounces getBounces() {
        return this.backingStore.get("bounces");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("bounces", (n) -> { this.setBounces(n.getObjectValue(AttentionBounces::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getStringValue()); });
        deserializerMap.put("object", (n) -> { this.setObject(n.getObjectValue(AttentionWebhookDataObject::createFromDiscriminatorValue)); });
        deserializerMap.put("resolvedAt", (n) -> { this.setResolvedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("startedAt", (n) -> { this.setStartedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind, an open enum (ADR 0345): `AttentionWebhookKind` lists the kinds known today, and a later release may add one, so a receiver accepts a string it does not know and ignores it. It is a plain string, as the generators ogen and Kiota cannot take `anyOf` of a string and its enum.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the object property value. The object property
     * @return a {@link AttentionWebhookDataObject}
     */
    @jakarta.annotation.Nullable
    public AttentionWebhookDataObject getObject() {
        return this.backingStore.get("object");
    }
    /**
     * Gets the resolvedAt property value. When the observer first found the item clear; null on needs_attention.opened.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getResolvedAt() {
        return this.backingStore.get("resolvedAt");
    }
    /**
     * Gets the startedAt property value. When the source became blocked, or when first observed blocked if the source has no start time.
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getStartedAt() {
        return this.backingStore.get("startedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("bounces", this.getBounces());
        writer.writeStringValue("kind", this.getKind());
        writer.writeObjectValue("object", this.getObject());
        writer.writeObjectValue("resolvedAt", this.getResolvedAt());
        writer.writeOffsetDateTimeValue("startedAt", this.getStartedAt());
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
     * Sets the bounces property value. The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, as they stood when the item opened; null on any other item and on needs_attention.resolved.
     * @param value Value to set for the bounces property.
     */
    public void setBounces(@jakarta.annotation.Nullable final AttentionBounces value) {
        this.backingStore.set("bounces", value);
    }
    /**
     * Sets the kind property value. The kind, an open enum (ADR 0345): `AttentionWebhookKind` lists the kinds known today, and a later release may add one, so a receiver accepts a string it does not know and ignores it. It is a plain string, as the generators ogen and Kiota cannot take `anyOf` of a string and its enum.
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the object property value. The object property
     * @param value Value to set for the object property.
     */
    public void setObject(@jakarta.annotation.Nullable final AttentionWebhookDataObject value) {
        this.backingStore.set("object", value);
    }
    /**
     * Sets the resolvedAt property value. When the observer first found the item clear; null on needs_attention.opened.
     * @param value Value to set for the resolvedAt property.
     */
    public void setResolvedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("resolvedAt", value);
    }
    /**
     * Sets the startedAt property value. When the source became blocked, or when first observed blocked if the source has no start time.
     * @param value Value to set for the startedAt property.
     */
    public void setStartedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("startedAt", value);
    }
}
