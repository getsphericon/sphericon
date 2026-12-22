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
 * One request the app made to a Webhook endpoint, kept for 30 days (ADR 0345).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WebhookAttemptResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WebhookAttemptResource} and sets the default values.
     */
    public WebhookAttemptResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WebhookAttemptResource}
     */
    @jakarta.annotation.Nonnull
    public static WebhookAttemptResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WebhookAttemptResource();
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
     * Gets the createdAt property value. When the request was made
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the deliveryId property value. The delivery&apos;s `webhook-id`, shared by every attempt at the same delivery
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDeliveryId() {
        return this.backingStore.get("deliveryId");
    }
    /**
     * Gets the eventType property value. The type of the event the request carried
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getEventType() {
        return this.backingStore.get("eventType");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(9);
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("deliveryId", (n) -> { this.setDeliveryId(n.getStringValue()); });
        deserializerMap.put("eventType", (n) -> { this.setEventType(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(WebhookErrorKind::forValue)); });
        deserializerMap.put("origin", (n) -> { this.setOrigin(n.getEnumValue(WebhookAttemptOrigin::forValue)); });
        deserializerMap.put("outcome", (n) -> { this.setOutcome(n.getEnumValue(WebhookAttemptOutcome::forValue)); });
        deserializerMap.put("status", (n) -> { this.setStatus(n.getIntegerValue()); });
        deserializerMap.put("webhookId", (n) -> { this.setWebhookId(n.getStringValue()); });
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
     * Gets the kind property value. Why the request failed; absent when it was delivered
     * @return a {@link WebhookErrorKind}
     */
    @jakarta.annotation.Nullable
    public WebhookErrorKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the origin property value. How the attempt was made
     * @return a {@link WebhookAttemptOrigin}
     */
    @jakarta.annotation.Nullable
    public WebhookAttemptOrigin getOrigin() {
        return this.backingStore.get("origin");
    }
    /**
     * Gets the outcome property value. `delivered` when the receiver answered 2xx, `failed` otherwise
     * @return a {@link WebhookAttemptOutcome}
     */
    @jakarta.annotation.Nullable
    public WebhookAttemptOutcome getOutcome() {
        return this.backingStore.get("outcome");
    }
    /**
     * Gets the status property value. The HTTP status the receiver answered, when it answered
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getStatus() {
        return this.backingStore.get("status");
    }
    /**
     * Gets the webhookId property value. The Webhook endpoint the request was made to
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getWebhookId() {
        return this.backingStore.get("webhookId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeStringValue("deliveryId", this.getDeliveryId());
        writer.writeStringValue("eventType", this.getEventType());
        writer.writeStringValue("id", this.getId());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeEnumValue("origin", this.getOrigin());
        writer.writeEnumValue("outcome", this.getOutcome());
        writer.writeIntegerValue("status", this.getStatus());
        writer.writeStringValue("webhookId", this.getWebhookId());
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
     * Sets the createdAt property value. When the request was made
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the deliveryId property value. The delivery&apos;s `webhook-id`, shared by every attempt at the same delivery
     * @param value Value to set for the deliveryId property.
     */
    public void setDeliveryId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("deliveryId", value);
    }
    /**
     * Sets the eventType property value. The type of the event the request carried
     * @param value Value to set for the eventType property.
     */
    public void setEventType(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("eventType", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the kind property value. Why the request failed; absent when it was delivered
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final WebhookErrorKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the origin property value. How the attempt was made
     * @param value Value to set for the origin property.
     */
    public void setOrigin(@jakarta.annotation.Nullable final WebhookAttemptOrigin value) {
        this.backingStore.set("origin", value);
    }
    /**
     * Sets the outcome property value. `delivered` when the receiver answered 2xx, `failed` otherwise
     * @param value Value to set for the outcome property.
     */
    public void setOutcome(@jakarta.annotation.Nullable final WebhookAttemptOutcome value) {
        this.backingStore.set("outcome", value);
    }
    /**
     * Sets the status property value. The HTTP status the receiver answered, when it answered
     * @param value Value to set for the status property.
     */
    public void setStatus(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("status", value);
    }
    /**
     * Sets the webhookId property value. The Webhook endpoint the request was made to
     * @param value Value to set for the webhookId property.
     */
    public void setWebhookId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("webhookId", value);
    }
}
