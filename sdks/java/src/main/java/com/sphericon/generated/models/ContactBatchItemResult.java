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
 * Per-item result of a contacts batch, in request order
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ContactBatchItemResult implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ContactBatchItemResult} and sets the default values.
     */
    public ContactBatchItemResult() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ContactBatchItemResult}
     */
    @jakarta.annotation.Nonnull
    public static ContactBatchItemResult createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ContactBatchItemResult();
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
     * Gets the contactId property value. The contact the item resolved to; absent when failed
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the error property value. Why a `failed` item was refused, shaped like the problem the item alone would have beenanswered with: its `code`, `status`, `detail` and `errors`, whose pointers are into therequest (`/contacts/1/email`). Null when the item succeeded
     * @return a {@link ProblemDetails}
     */
    @jakarta.annotation.Nullable
    public ProblemDetails getError() {
        return this.backingStore.get("error");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getStringValue()); });
        deserializerMap.put("error", (n) -> { this.setError(n.getObjectValue(ProblemDetails::createFromDiscriminatorValue)); });
        deserializerMap.put("index", (n) -> { this.setIndex(n.getIntegerValue()); });
        deserializerMap.put("status", (n) -> { this.setStatus(n.getEnumValue(ContactBatchStatus::forValue)); });
        deserializerMap.put("warnings", (n) -> { this.setWarnings(n.getCollectionOfEnumValues(ContactBatchWarning::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the index property value. Zero-based position of the item in the request
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getIndex() {
        return this.backingStore.get("index");
    }
    /**
     * Gets the status property value. created or updated on success; failed when the item was rejected
     * @return a {@link ContactBatchStatus}
     */
    @jakarta.annotation.Nullable
    public ContactBatchStatus getStatus() {
        return this.backingStore.get("status");
    }
    /**
     * Gets the warnings property value. Traits of the item worth a look; absent when there are none or the item failed
     * @return a {@link java.util.List<ContactBatchWarning>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ContactBatchWarning> getWarnings() {
        return this.backingStore.get("warnings");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("contactId", this.getContactId());
        writer.writeObjectValue("error", this.getError());
        writer.writeIntegerValue("index", this.getIndex());
        writer.writeEnumValue("status", this.getStatus());
        writer.writeCollectionOfEnumValues("warnings", this.getWarnings());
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
     * Sets the contactId property value. The contact the item resolved to; absent when failed
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the error property value. Why a `failed` item was refused, shaped like the problem the item alone would have beenanswered with: its `code`, `status`, `detail` and `errors`, whose pointers are into therequest (`/contacts/1/email`). Null when the item succeeded
     * @param value Value to set for the error property.
     */
    public void setError(@jakarta.annotation.Nullable final ProblemDetails value) {
        this.backingStore.set("error", value);
    }
    /**
     * Sets the index property value. Zero-based position of the item in the request
     * @param value Value to set for the index property.
     */
    public void setIndex(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("index", value);
    }
    /**
     * Sets the status property value. created or updated on success; failed when the item was rejected
     * @param value Value to set for the status property.
     */
    public void setStatus(@jakarta.annotation.Nullable final ContactBatchStatus value) {
        this.backingStore.set("status", value);
    }
    /**
     * Sets the warnings property value. Traits of the item worth a look; absent when there are none or the item failed
     * @param value Value to set for the warnings property.
     */
    public void setWarnings(@jakarta.annotation.Nullable final java.util.List<ContactBatchWarning> value) {
        this.backingStore.set("warnings", value);
    }
}
