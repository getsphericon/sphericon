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
 * A Split, as a request writes it. Its paths&apos; weights sum to 100.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SplitStepInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SplitStepInput} and sets the default values.
     */
    public SplitStepInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setConversionWindowDays(7);
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SplitStepInput}
     */
    @jakarta.annotation.Nonnull
    public static SplitStepInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SplitStepInput();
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
     * Gets the conversionWindowDays property value. How long after an Enrollment passes the Split its goal still counts for the Split&apos;s path, indays, 1 to 30 (ADR 0192). 7 when omitted.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getConversionWindowDays() {
        return this.backingStore.get("conversionWindowDays");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("conversionWindowDays", (n) -> { this.setConversionWindowDays(n.getIntegerValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("paths", (n) -> { this.setPaths(n.getCollectionOfObjectValues(SplitPathInput::createFromDiscriminatorValue)); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(SplitStepInputType::forValue)); });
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
     * Gets the paths property value. The paths, in order: two to ten. The first is the control every other path is compared with.
     * @return a {@link java.util.List<SplitPathInput>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<SplitPathInput> getPaths() {
        return this.backingStore.get("paths");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link SplitStepInputType}
     */
    @jakarta.annotation.Nullable
    public SplitStepInputType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("conversionWindowDays", this.getConversionWindowDays());
        writer.writeUUIDValue("id", this.getId());
        writer.writeCollectionOfObjectValues("paths", this.getPaths());
        writer.writeEnumValue("type", this.getType());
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
     * Sets the conversionWindowDays property value. How long after an Enrollment passes the Split its goal still counts for the Split&apos;s path, indays, 1 to 30 (ADR 0192). 7 when omitted.
     * @param value Value to set for the conversionWindowDays property.
     */
    public void setConversionWindowDays(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("conversionWindowDays", value);
    }
    /**
     * Sets the id property value. The Step&apos;s id; omitted, the Step is given one
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the paths property value. The paths, in order: two to ten. The first is the control every other path is compared with.
     * @param value Value to set for the paths property.
     */
    public void setPaths(@jakarta.annotation.Nullable final java.util.List<SplitPathInput> value) {
        this.backingStore.set("paths", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final SplitStepInputType value) {
        this.backingStore.set("type", value);
    }
}
