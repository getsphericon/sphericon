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
 * An anonymous device (visitor) bound to the contact
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ContactExportVisitor implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ContactExportVisitor} and sets the default values.
     */
    public ContactExportVisitor() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ContactExportVisitor}
     */
    @jakarta.annotation.Nonnull
    public static ContactExportVisitor createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ContactExportVisitor();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("lastSeenAt", (n) -> { this.setLastSeenAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("namespace", (n) -> { this.setNamespace(n.getEnumValue(ContactExportVisitorNamespace::forValue)); });
        deserializerMap.put("visitorId", (n) -> { this.setVisitorId(n.getStringValue()); });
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
     * Gets the lastSeenAt property value. When the visitor was last seen
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getLastSeenAt() {
        return this.backingStore.get("lastSeenAt");
    }
    /**
     * Gets the namespace property value. Whose id it is: the tracker&apos;s or a customer data platform&apos;s
     * @return a {@link ContactExportVisitorNamespace}
     */
    @jakarta.annotation.Nullable
    public ContactExportVisitorNamespace getNamespace() {
        return this.backingStore.get("namespace");
    }
    /**
     * Gets the visitorId property value. The visitor id the tracker or the platform assigned
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getVisitorId() {
        return this.backingStore.get("visitorId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeStringValue("id", this.getId());
        writer.writeOffsetDateTimeValue("lastSeenAt", this.getLastSeenAt());
        writer.writeEnumValue("namespace", this.getNamespace());
        writer.writeStringValue("visitorId", this.getVisitorId());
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
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the lastSeenAt property value. When the visitor was last seen
     * @param value Value to set for the lastSeenAt property.
     */
    public void setLastSeenAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("lastSeenAt", value);
    }
    /**
     * Sets the namespace property value. Whose id it is: the tracker&apos;s or a customer data platform&apos;s
     * @param value Value to set for the namespace property.
     */
    public void setNamespace(@jakarta.annotation.Nullable final ContactExportVisitorNamespace value) {
        this.backingStore.set("namespace", value);
    }
    /**
     * Sets the visitorId property value. The visitor id the tracker or the platform assigned
     * @param value Value to set for the visitorId property.
     */
    public void setVisitorId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("visitorId", value);
    }
}
