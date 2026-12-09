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
 * The failure state of an endpoint that is currently failing; absent while it is healthy.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WebhookFailure implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WebhookFailure} and sets the default values.
     */
    public WebhookFailure() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WebhookFailure}
     */
    @jakarta.annotation.Nonnull
    public static WebhookFailure createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WebhookFailure();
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
     * Gets the consecutiveFailures property value. Deliveries that failed in a row
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getConsecutiveFailures() {
        return this.backingStore.get("consecutiveFailures");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("consecutiveFailures", (n) -> { this.setConsecutiveFailures(n.getIntegerValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(WebhookErrorKind::forValue)); });
        deserializerMap.put("lastFailureAt", (n) -> { this.setLastFailureAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("since", (n) -> { this.setSince(n.getOffsetDateTimeValue()); });
        deserializerMap.put("status", (n) -> { this.setStatus(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. Kind of the latest failure
     * @return a {@link WebhookErrorKind}
     */
    @jakarta.annotation.Nullable
    public WebhookErrorKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the lastFailureAt property value. When the latest delivery failed
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getLastFailureAt() {
        return this.backingStore.get("lastFailureAt");
    }
    /**
     * Gets the since property value. When the current run of failures began
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getSince() {
        return this.backingStore.get("since");
    }
    /**
     * Gets the status property value. HTTP status of the latest failure; present only for kind `http_status`
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getStatus() {
        return this.backingStore.get("status");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("consecutiveFailures", this.getConsecutiveFailures());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeOffsetDateTimeValue("lastFailureAt", this.getLastFailureAt());
        writer.writeOffsetDateTimeValue("since", this.getSince());
        writer.writeIntegerValue("status", this.getStatus());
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
     * Sets the consecutiveFailures property value. Deliveries that failed in a row
     * @param value Value to set for the consecutiveFailures property.
     */
    public void setConsecutiveFailures(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("consecutiveFailures", value);
    }
    /**
     * Sets the kind property value. Kind of the latest failure
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final WebhookErrorKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the lastFailureAt property value. When the latest delivery failed
     * @param value Value to set for the lastFailureAt property.
     */
    public void setLastFailureAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("lastFailureAt", value);
    }
    /**
     * Sets the since property value. When the current run of failures began
     * @param value Value to set for the since property.
     */
    public void setSince(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("since", value);
    }
    /**
     * Sets the status property value. HTTP status of the latest failure; present only for kind `http_status`
     * @param value Value to set for the status property.
     */
    public void setStatus(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("status", value);
    }
}
