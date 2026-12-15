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
import java.util.UUID;
/**
 * A Step that gives one Custom field of the Contact a value, or clears it, as the Enrollment goes on to its next Step (ADR 0125). It is a Rule&apos;s Set field Action with the Step&apos;s id beside it. It never creates a Custom field and never writes a core attribute. The write is the `system` actor&apos;s and records `contact.field_changed` only when the value changes. Where the source (the `event` the Enrollment began with, the Event a Wait for event arrived on, or the body an earlier HTTP step kept) lacks the property, the Step is skipped with `no_property`; where the field&apos;s type does not read the value, with `type_mismatch`; where the field is gone from the catalogue or changed type since the version was published, with `no_field`. The Enrollment goes on in every case.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SetFieldStep implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SetFieldStep} and sets the default values.
     */
    public SetFieldStep() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SetFieldStep}
     */
    @jakarta.annotation.Nonnull
    public static SetFieldStep createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SetFieldStep();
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
     * Gets the field property value. The Custom field&apos;s key, one of the Workspace&apos;s catalogue
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getField() {
        return this.backingStore.get("field");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("field", (n) -> { this.setField(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(SetFieldStepType::forValue)); });
        deserializerMap.put("value", (n) -> { this.setValue(n.getObjectValue(SetFieldStepValue::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The Step&apos;s id
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link SetFieldStepType}
     */
    @jakarta.annotation.Nullable
    public SetFieldStepType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the value property value. What it writes
     * @return a {@link SetFieldStepValue}
     */
    @jakarta.annotation.Nullable
    public SetFieldStepValue getValue() {
        return this.backingStore.get("value");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("field", this.getField());
        writer.writeUUIDValue("id", this.getId());
        writer.writeEnumValue("type", this.getType());
        writer.writeObjectValue("value", this.getValue());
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
     * Sets the field property value. The Custom field&apos;s key, one of the Workspace&apos;s catalogue
     * @param value Value to set for the field property.
     */
    public void setField(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("field", value);
    }
    /**
     * Sets the id property value. The Step&apos;s id
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final SetFieldStepType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the value property value. What it writes
     * @param value Value to set for the value property.
     */
    public void setValue(@jakarta.annotation.Nullable final SetFieldStepValue value) {
        this.backingStore.set("value", value);
    }
}
