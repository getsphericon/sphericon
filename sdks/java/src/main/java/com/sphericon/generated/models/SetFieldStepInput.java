package com.sphericon.generated.models;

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
 * A Step that sets a Custom field, as a request writes it. A key the catalogue has no field of, and a literal the field&apos;s type does not read, are refused.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SetFieldStepInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SetFieldStepInput} and sets the default values.
     */
    public SetFieldStepInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SetFieldStepInput}
     */
    @jakarta.annotation.Nonnull
    public static SetFieldStepInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SetFieldStepInput();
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
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(SetFieldStepInputType::forValue)); });
        deserializerMap.put("value", (n) -> { this.setValue(n.getObjectValue(SetFieldStepValueInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The Step&apos;s id; omitted, the Step is given one
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link SetFieldStepInputType}
     */
    @jakarta.annotation.Nullable
    public SetFieldStepInputType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the value property value. What it writes: a Step copies a property of `trigger`, the Event the Enrollment began with, of `awaited`, the Event an earlier Wait for event arrived on, or of the body of an earlier HTTP step&apos;s response (`http`)
     * @return a {@link SetFieldStepValueInput}
     */
    @jakarta.annotation.Nullable
    public SetFieldStepValueInput getValue() {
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
     * Sets the id property value. The Step&apos;s id; omitted, the Step is given one
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final SetFieldStepInputType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the value property value. What it writes: a Step copies a property of `trigger`, the Event the Enrollment began with, of `awaited`, the Event an earlier Wait for event arrived on, or of the body of an earlier HTTP step&apos;s response (`http`)
     * @param value Value to set for the value property.
     */
    public void setValue(@jakarta.annotation.Nullable final SetFieldStepValueInput value) {
        this.backingStore.set("value", value);
    }
}
