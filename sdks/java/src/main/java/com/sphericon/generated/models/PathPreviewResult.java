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
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PathPreviewResult implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link PathPreviewResult} and sets the default values.
     */
    public PathPreviewResult() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link PathPreviewResult}
     */
    @jakarta.annotation.Nonnull
    public static PathPreviewResult createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new PathPreviewResult();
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("keyValue", (n) -> { this.setKeyValue(n.getStringValue()); });
        deserializerMap.put("nextOccurrence", (n) -> { this.setNextOccurrence(n.getOffsetDateTimeValue()); });
        deserializerMap.put("steps", (n) -> { this.setSteps(n.getCollectionOfObjectValues(PathPreviewStep::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the keyValue property value. The keyValue property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getKeyValue() {
        return this.backingStore.get("keyValue");
    }
    /**
     * Gets the nextOccurrence property value. The nextOccurrence property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getNextOccurrence() {
        return this.backingStore.get("nextOccurrence");
    }
    /**
     * Gets the steps property value. The steps property
     * @return a {@link java.util.List<PathPreviewStep>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<PathPreviewStep> getSteps() {
        return this.backingStore.get("steps");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("keyValue", this.getKeyValue());
        writer.writeOffsetDateTimeValue("nextOccurrence", this.getNextOccurrence());
        writer.writeCollectionOfObjectValues("steps", this.getSteps());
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
     * Sets the keyValue property value. The keyValue property
     * @param value Value to set for the keyValue property.
     */
    public void setKeyValue(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("keyValue", value);
    }
    /**
     * Sets the nextOccurrence property value. The nextOccurrence property
     * @param value Value to set for the nextOccurrence property.
     */
    public void setNextOccurrence(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("nextOccurrence", value);
    }
    /**
     * Sets the steps property value. The steps property
     * @param value Value to set for the steps property.
     */
    public void setSteps(@jakarta.annotation.Nullable final java.util.List<PathPreviewStep> value) {
        this.backingStore.set("steps", value);
    }
}
