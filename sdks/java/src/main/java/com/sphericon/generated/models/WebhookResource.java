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
 * Outbound webhook endpoint. The HMAC signing secret is deliberately absent:it is never returned through the external API (view it in the app).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WebhookResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WebhookResource} and sets the default values.
     */
    public WebhookResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WebhookResource}
     */
    @jakarta.annotation.Nonnull
    public static WebhookResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WebhookResource();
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
     * Gets the apiVersion property value. The version of the API the endpoint was created at and pins (ADR 0222). Each delivery names it inits `Sphericon-Version` header. Only one version exists, so the payload does not depend on it yet:once a second version exists, the payload is shaped by it
     * @return a {@link ApiVersion}
     */
    @jakarta.annotation.Nullable
    public ApiVersion getApiVersion() {
        return this.backingStore.get("apiVersion");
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
     * Gets the createdAt property value. Creation timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the disabledAt property value. When the endpoint was turned off; absent while it is enabled
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getDisabledAt() {
        return this.backingStore.get("disabledAt");
    }
    /**
     * Gets the disabledReason property value. Why the endpoint is off; present exactly when `disabledAt` is
     * @return a {@link WebhookDisabledReason}
     */
    @jakarta.annotation.Nullable
    public WebhookDisabledReason getDisabledReason() {
        return this.backingStore.get("disabledReason");
    }
    /**
     * Gets the enabled property value. Whether the endpoint receives deliveries: true while it has no `disabledAt`
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getEnabled() {
        return this.backingStore.get("enabled");
    }
    /**
     * Gets the eventTypes property value. Event names to receive. An empty filter receives all Workspace Events.`audit.entry`, `needs_attention.opened` and `needs_attention.resolved` are delivered only when named.
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getEventTypes() {
        return this.backingStore.get("eventTypes");
    }
    /**
     * Gets the failure property value. Present while deliveries are failing; cleared by the next 2xx
     * @return a {@link WebhookFailure}
     */
    @jakarta.annotation.Nullable
    public WebhookFailure getFailure() {
        return this.backingStore.get("failure");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(11);
        deserializerMap.put("apiVersion", (n) -> { this.setApiVersion(n.getEnumValue(ApiVersion::forValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("disabledAt", (n) -> { this.setDisabledAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("disabledReason", (n) -> { this.setDisabledReason(n.getEnumValue(WebhookDisabledReason::forValue)); });
        deserializerMap.put("enabled", (n) -> { this.setEnabled(n.getBooleanValue()); });
        deserializerMap.put("eventTypes", (n) -> { this.setEventTypes(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("failure", (n) -> { this.setFailure(n.getObjectValue(WebhookFailure::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("url", (n) -> { this.setUrl(n.getStringValue()); });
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
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer&apos;s `ETag`: an update names it in `If-Match`
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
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
     * Gets the url property value. Destination URL events are POSTed to
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getUrl() {
        return this.backingStore.get("url");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("apiVersion", this.getApiVersion());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeOffsetDateTimeValue("disabledAt", this.getDisabledAt());
        writer.writeEnumValue("disabledReason", this.getDisabledReason());
        writer.writeBooleanValue("enabled", this.getEnabled());
        writer.writeCollectionOfPrimitiveValues("eventTypes", this.getEventTypes());
        writer.writeObjectValue("failure", this.getFailure());
        writer.writeStringValue("id", this.getId());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeOffsetDateTimeValue("updatedAt", this.getUpdatedAt());
        writer.writeStringValue("url", this.getUrl());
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
     * Sets the apiVersion property value. The version of the API the endpoint was created at and pins (ADR 0222). Each delivery names it inits `Sphericon-Version` header. Only one version exists, so the payload does not depend on it yet:once a second version exists, the payload is shaped by it
     * @param value Value to set for the apiVersion property.
     */
    public void setApiVersion(@jakarta.annotation.Nullable final ApiVersion value) {
        this.backingStore.set("apiVersion", value);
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
     * Sets the createdAt property value. Creation timestamp
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the disabledAt property value. When the endpoint was turned off; absent while it is enabled
     * @param value Value to set for the disabledAt property.
     */
    public void setDisabledAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("disabledAt", value);
    }
    /**
     * Sets the disabledReason property value. Why the endpoint is off; present exactly when `disabledAt` is
     * @param value Value to set for the disabledReason property.
     */
    public void setDisabledReason(@jakarta.annotation.Nullable final WebhookDisabledReason value) {
        this.backingStore.set("disabledReason", value);
    }
    /**
     * Sets the enabled property value. Whether the endpoint receives deliveries: true while it has no `disabledAt`
     * @param value Value to set for the enabled property.
     */
    public void setEnabled(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("enabled", value);
    }
    /**
     * Sets the eventTypes property value. Event names to receive. An empty filter receives all Workspace Events.`audit.entry`, `needs_attention.opened` and `needs_attention.resolved` are delivered only when named.
     * @param value Value to set for the eventTypes property.
     */
    public void setEventTypes(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("eventTypes", value);
    }
    /**
     * Sets the failure property value. Present while deliveries are failing; cleared by the next 2xx
     * @param value Value to set for the failure property.
     */
    public void setFailure(@jakarta.annotation.Nullable final WebhookFailure value) {
        this.backingStore.set("failure", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer&apos;s `ETag`: an update names it in `If-Match`
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
    /**
     * Sets the url property value. Destination URL events are POSTed to
     * @param value Value to set for the url property.
     */
    public void setUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("url", value);
    }
}
