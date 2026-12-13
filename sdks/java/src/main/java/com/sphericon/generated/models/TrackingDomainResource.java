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
 * A Tracking domain of the Workspace (ADR 0071): a host of its own on which the links of its mail and the first-party tracker are served
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TrackingDomainResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TrackingDomainResource} and sets the default values.
     */
    public TrackingDomainResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TrackingDomainResource}
     */
    @jakarta.annotation.Nonnull
    public static TrackingDomainResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TrackingDomainResource();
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
     * Gets the createdAt property value. Creation timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(12);
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("host", (n) -> { this.setHost(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("lastCheckedAt", (n) -> { this.setLastCheckedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("ownershipRecord", (n) -> { this.setOwnershipRecord(n.getObjectValue(DnsRecord::createFromDiscriminatorValue)); });
        deserializerMap.put("reason", (n) -> { this.setReason(n.getEnumValue(TrackingReason::forValue)); });
        deserializerMap.put("record", (n) -> { this.setRecord(n.getObjectValue(CnameRecord::createFromDiscriminatorValue)); });
        deserializerMap.put("rotationState", (n) -> { this.setRotationState(n.getEnumValue(TrackingDomainRotationState::forValue)); });
        deserializerMap.put("servedAt", (n) -> { this.setServedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("servingState", (n) -> { this.setServingState(n.getEnumValue(TrackingDomainServingState::forValue)); });
        deserializerMap.put("servingStateChangedAt", (n) -> { this.setServingStateChangedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the host property value. The host, lower case with IDN as punycode, e.g. &quot;t.example.com&quot;
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getHost() {
        return this.backingStore.get("host");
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
     * Gets the lastCheckedAt property value. When the host was most recently checked (null = never)
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getLastCheckedAt() {
        return this.backingStore.get("lastCheckedAt");
    }
    /**
     * Gets the ownershipRecord property value. The TXT record to publish beside the CNAME, which shows the host is this Workspace&apos;s: everycheck needs both (ADR 0173)
     * @return a {@link DnsRecord}
     */
    @jakarta.annotation.Nullable
    public DnsRecord getOwnershipRecord() {
        return this.backingStore.get("ownershipRecord");
    }
    /**
     * Gets the reason property value. Why the host is not advancing; absent when nothing holds it back
     * @return a {@link TrackingReason}
     */
    @jakarta.annotation.Nullable
    public TrackingReason getReason() {
        return this.backingStore.get("reason");
    }
    /**
     * Gets the record property value. The CNAME to publish
     * @return a {@link CnameRecord}
     */
    @jakarta.annotation.Nullable
    public CnameRecord getRecord() {
        return this.backingStore.get("record");
    }
    /**
     * Gets the rotationState property value. What the host does for the Workspace
     * @return a {@link TrackingDomainRotationState}
     */
    @jakarta.annotation.Nullable
    public TrackingDomainRotationState getRotationState() {
        return this.backingStore.get("rotationState");
    }
    /**
     * Gets the servedAt property value. When the host first served (null = never): only a host that served is retired rather than deleted
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getServedAt() {
        return this.backingStore.get("servedAt");
    }
    /**
     * Gets the servingState property value. Where the host is on its way to serving
     * @return a {@link TrackingDomainServingState}
     */
    @jakarta.annotation.Nullable
    public TrackingDomainServingState getServingState() {
        return this.backingStore.get("servingState");
    }
    /**
     * Gets the servingStateChangedAt property value. When the serving state most recently changed (null = never)
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getServingStateChangedAt() {
        return this.backingStore.get("servingStateChangedAt");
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
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeStringValue("host", this.getHost());
        writer.writeStringValue("id", this.getId());
        writer.writeObjectValue("lastCheckedAt", this.getLastCheckedAt());
        writer.writeObjectValue("ownershipRecord", this.getOwnershipRecord());
        writer.writeEnumValue("reason", this.getReason());
        writer.writeObjectValue("record", this.getRecord());
        writer.writeEnumValue("rotationState", this.getRotationState());
        writer.writeObjectValue("servedAt", this.getServedAt());
        writer.writeEnumValue("servingState", this.getServingState());
        writer.writeObjectValue("servingStateChangedAt", this.getServingStateChangedAt());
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
     * Sets the host property value. The host, lower case with IDN as punycode, e.g. &quot;t.example.com&quot;
     * @param value Value to set for the host property.
     */
    public void setHost(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("host", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the lastCheckedAt property value. When the host was most recently checked (null = never)
     * @param value Value to set for the lastCheckedAt property.
     */
    public void setLastCheckedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("lastCheckedAt", value);
    }
    /**
     * Sets the ownershipRecord property value. The TXT record to publish beside the CNAME, which shows the host is this Workspace&apos;s: everycheck needs both (ADR 0173)
     * @param value Value to set for the ownershipRecord property.
     */
    public void setOwnershipRecord(@jakarta.annotation.Nullable final DnsRecord value) {
        this.backingStore.set("ownershipRecord", value);
    }
    /**
     * Sets the reason property value. Why the host is not advancing; absent when nothing holds it back
     * @param value Value to set for the reason property.
     */
    public void setReason(@jakarta.annotation.Nullable final TrackingReason value) {
        this.backingStore.set("reason", value);
    }
    /**
     * Sets the record property value. The CNAME to publish
     * @param value Value to set for the record property.
     */
    public void setRecord(@jakarta.annotation.Nullable final CnameRecord value) {
        this.backingStore.set("record", value);
    }
    /**
     * Sets the rotationState property value. What the host does for the Workspace
     * @param value Value to set for the rotationState property.
     */
    public void setRotationState(@jakarta.annotation.Nullable final TrackingDomainRotationState value) {
        this.backingStore.set("rotationState", value);
    }
    /**
     * Sets the servedAt property value. When the host first served (null = never): only a host that served is retired rather than deleted
     * @param value Value to set for the servedAt property.
     */
    public void setServedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("servedAt", value);
    }
    /**
     * Sets the servingState property value. Where the host is on its way to serving
     * @param value Value to set for the servingState property.
     */
    public void setServingState(@jakarta.annotation.Nullable final TrackingDomainServingState value) {
        this.backingStore.set("servingState", value);
    }
    /**
     * Sets the servingStateChangedAt property value. When the serving state most recently changed (null = never)
     * @param value Value to set for the servingStateChangedAt property.
     */
    public void setServingStateChangedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("servingStateChangedAt", value);
    }
    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
}
