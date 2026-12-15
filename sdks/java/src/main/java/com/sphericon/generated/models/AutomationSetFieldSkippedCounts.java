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
 * How many times a Set field step was skipped, by reason
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationSetFieldSkippedCounts implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationSetFieldSkippedCounts} and sets the default values.
     */
    public AutomationSetFieldSkippedCounts() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationSetFieldSkippedCounts}
     */
    @jakarta.annotation.Nonnull
    public static AutomationSetFieldSkippedCounts createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationSetFieldSkippedCounts();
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
        deserializerMap.put("noField", (n) -> { this.setNoField(n.getIntegerValue()); });
        deserializerMap.put("noProperty", (n) -> { this.setNoProperty(n.getIntegerValue()); });
        deserializerMap.put("typeMismatch", (n) -> { this.setTypeMismatch(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the noField property value. The field is gone from the catalogue, or its type changed since the version was published
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getNoField() {
        return this.backingStore.get("noField");
    }
    /**
     * Gets the noProperty property value. The `event` the Enrollment began with lacked the property
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getNoProperty() {
        return this.backingStore.get("noProperty");
    }
    /**
     * Gets the typeMismatch property value. The field&apos;s type does not read the value copied
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getTypeMismatch() {
        return this.backingStore.get("typeMismatch");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("noField", this.getNoField());
        writer.writeIntegerValue("noProperty", this.getNoProperty());
        writer.writeIntegerValue("typeMismatch", this.getTypeMismatch());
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
     * Sets the noField property value. The field is gone from the catalogue, or its type changed since the version was published
     * @param value Value to set for the noField property.
     */
    public void setNoField(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("noField", value);
    }
    /**
     * Sets the noProperty property value. The `event` the Enrollment began with lacked the property
     * @param value Value to set for the noProperty property.
     */
    public void setNoProperty(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("noProperty", value);
    }
    /**
     * Sets the typeMismatch property value. The field&apos;s type does not read the value copied
     * @param value Value to set for the typeMismatch property.
     */
    public void setTypeMismatch(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("typeMismatch", value);
    }
}
