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
 * A Step that holds the Enrollment until a calendar moment, as a request writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WaitUntilStepInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WaitUntilStepInput} and sets the default values.
     */
    public WaitUntilStepInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WaitUntilStepInput}
     */
    @jakarta.annotation.Nonnull
    public static WaitUntilStepInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WaitUntilStepInput();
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
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(WaitUntilStepInputType::forValue)); });
        deserializerMap.put("until", (n) -> { this.setUntil(n.getObjectValue(WaitUntilMomentInput::createFromDiscriminatorValue)); });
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
     * @return a {@link WaitUntilStepInputType}
     */
    @jakarta.annotation.Nullable
    public WaitUntilStepInputType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the until property value. The moment the Enrollment waits for
     * @return a {@link WaitUntilMomentInput}
     */
    @jakarta.annotation.Nullable
    public WaitUntilMomentInput getUntil() {
        return this.backingStore.get("until");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeUUIDValue("id", this.getId());
        writer.writeEnumValue("type", this.getType());
        writer.writeObjectValue("until", this.getUntil());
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
    public void setType(@jakarta.annotation.Nullable final WaitUntilStepInputType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the until property value. The moment the Enrollment waits for
     * @param value Value to set for the until property.
     */
    public void setUntil(@jakarta.annotation.Nullable final WaitUntilMomentInput value) {
        this.backingStore.set("until", value);
    }
}
