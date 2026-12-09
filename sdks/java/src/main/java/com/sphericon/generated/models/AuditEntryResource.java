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
 * One immutable Audit entry (Enterprise)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AuditEntryResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AuditEntryResource} and sets the default values.
     */
    public AuditEntryResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AuditEntryResource}
     */
    @jakarta.annotation.Nonnull
    public static AuditEntryResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AuditEntryResource();
    }
    /**
     * Gets the action property value. What was done
     * @return a {@link AuditAction}
     */
    @jakarta.annotation.Nullable
    public AuditAction getAction() {
        return this.backingStore.get("action");
    }
    /**
     * Gets the actor property value. Who did it
     * @return a {@link AuditActor}
     */
    @jakarta.annotation.Nullable
    public AuditActor getActor() {
        return this.backingStore.get("actor");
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
     * Gets the credential property value. What the actor acted with; null for the system, a staff member and work the server does for a User
     * @return a {@link AuditEntryResourceCredential}
     */
    @jakarta.annotation.Nullable
    public AuditEntryResourceCredential getCredential() {
        return this.backingStore.get("credential");
    }
    /**
     * Gets the diff property value. Before/after of the changed fields; secrets appear as changed only
     * @return a {@link AuditEntryResourceDiff}
     */
    @jakarta.annotation.Nullable
    public AuditEntryResourceDiff getDiff() {
        return this.backingStore.get("diff");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(10);
        deserializerMap.put("action", (n) -> { this.setAction(n.getEnumValue(AuditAction::forValue)); });
        deserializerMap.put("actor", (n) -> { this.setActor(n.getObjectValue(AuditActor::createFromDiscriminatorValue)); });
        deserializerMap.put("credential", (n) -> { this.setCredential(n.getObjectValue(AuditEntryResourceCredential::createFromDiscriminatorValue)); });
        deserializerMap.put("diff", (n) -> { this.setDiff(n.getObjectValue(AuditEntryResourceDiff::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("ip", (n) -> { this.setIp(n.getStringValue()); });
        deserializerMap.put("occurredAt", (n) -> { this.setOccurredAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("requestId", (n) -> { this.setRequestId(n.getStringValue()); });
        deserializerMap.put("target", (n) -> { this.setTarget(n.getObjectValue(AuditTarget::createFromDiscriminatorValue)); });
        deserializerMap.put("userAgent", (n) -> { this.setUserAgent(n.getStringValue()); });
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
     * Gets the ip property value. Client address of the change
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getIp() {
        return this.backingStore.get("ip");
    }
    /**
     * Gets the occurredAt property value. When the change happened
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getOccurredAt() {
        return this.backingStore.get("occurredAt");
    }
    /**
     * Gets the requestId property value. Request id of the change
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getRequestId() {
        return this.backingStore.get("requestId");
    }
    /**
     * Gets the target property value. What it was done to
     * @return a {@link AuditTarget}
     */
    @jakarta.annotation.Nullable
    public AuditTarget getTarget() {
        return this.backingStore.get("target");
    }
    /**
     * Gets the userAgent property value. Client user agent of the change
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getUserAgent() {
        return this.backingStore.get("userAgent");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("action", this.getAction());
        writer.writeObjectValue("actor", this.getActor());
        writer.writeObjectValue("credential", this.getCredential());
        writer.writeObjectValue("diff", this.getDiff());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("ip", this.getIp());
        writer.writeOffsetDateTimeValue("occurredAt", this.getOccurredAt());
        writer.writeStringValue("requestId", this.getRequestId());
        writer.writeObjectValue("target", this.getTarget());
        writer.writeStringValue("userAgent", this.getUserAgent());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the action property value. What was done
     * @param value Value to set for the action property.
     */
    public void setAction(@jakarta.annotation.Nullable final AuditAction value) {
        this.backingStore.set("action", value);
    }
    /**
     * Sets the actor property value. Who did it
     * @param value Value to set for the actor property.
     */
    public void setActor(@jakarta.annotation.Nullable final AuditActor value) {
        this.backingStore.set("actor", value);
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
     * Sets the credential property value. What the actor acted with; null for the system, a staff member and work the server does for a User
     * @param value Value to set for the credential property.
     */
    public void setCredential(@jakarta.annotation.Nullable final AuditEntryResourceCredential value) {
        this.backingStore.set("credential", value);
    }
    /**
     * Sets the diff property value. Before/after of the changed fields; secrets appear as changed only
     * @param value Value to set for the diff property.
     */
    public void setDiff(@jakarta.annotation.Nullable final AuditEntryResourceDiff value) {
        this.backingStore.set("diff", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the ip property value. Client address of the change
     * @param value Value to set for the ip property.
     */
    public void setIp(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("ip", value);
    }
    /**
     * Sets the occurredAt property value. When the change happened
     * @param value Value to set for the occurredAt property.
     */
    public void setOccurredAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("occurredAt", value);
    }
    /**
     * Sets the requestId property value. Request id of the change
     * @param value Value to set for the requestId property.
     */
    public void setRequestId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("requestId", value);
    }
    /**
     * Sets the target property value. What it was done to
     * @param value Value to set for the target property.
     */
    public void setTarget(@jakarta.annotation.Nullable final AuditTarget value) {
        this.backingStore.set("target", value);
    }
    /**
     * Sets the userAgent property value. Client user agent of the change
     * @param value Value to set for the userAgent property.
     */
    public void setUserAgent(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("userAgent", value);
    }
}
