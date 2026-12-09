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
 * A Branch, as a request writes it. Publish refuses it without `unknown` when a Condition countsan open or a click or tests the Enrollment&apos;s own message, and with `unknown` when none does.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BranchStepInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BranchStepInput} and sets the default values.
     */
    public BranchStepInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BranchStepInput}
     */
    @jakarta.annotation.Nonnull
    public static BranchStepInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new BranchStepInput();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("otherwise", (n) -> { this.setOtherwise(n.getObjectValue(AutomationPathInput::createFromDiscriminatorValue)); });
        deserializerMap.put("paths", (n) -> { this.setPaths(n.getCollectionOfObjectValues(BranchPathInput::createFromDiscriminatorValue)); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(BranchStepInputType::forValue)); });
        deserializerMap.put("unknown", (n) -> { this.setUnknown(n.getObjectValue(AutomationPathInput::createFromDiscriminatorValue)); });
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
     * Gets the otherwise property value. The path taken when no Condition holds
     * @return a {@link AutomationPathInput}
     */
    @jakarta.annotation.Nullable
    public AutomationPathInput getOtherwise() {
        return this.backingStore.get("otherwise");
    }
    /**
     * Gets the paths property value. The paths, in the order their Conditions are tested: one to nine, so that with `otherwise` aBranch has at most ten (`unknown` is not counted)
     * @return a {@link java.util.List<BranchPathInput>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<BranchPathInput> getPaths() {
        return this.backingStore.get("paths");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link BranchStepInputType}
     */
    @jakarta.annotation.Nullable
    public BranchStepInputType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the unknown property value. The path taken when the first Condition that does not fail is unknown
     * @return a {@link AutomationPathInput}
     */
    @jakarta.annotation.Nullable
    public AutomationPathInput getUnknown() {
        return this.backingStore.get("unknown");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeUUIDValue("id", this.getId());
        writer.writeObjectValue("otherwise", this.getOtherwise());
        writer.writeCollectionOfObjectValues("paths", this.getPaths());
        writer.writeEnumValue("type", this.getType());
        writer.writeObjectValue("unknown", this.getUnknown());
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
     * Sets the otherwise property value. The path taken when no Condition holds
     * @param value Value to set for the otherwise property.
     */
    public void setOtherwise(@jakarta.annotation.Nullable final AutomationPathInput value) {
        this.backingStore.set("otherwise", value);
    }
    /**
     * Sets the paths property value. The paths, in the order their Conditions are tested: one to nine, so that with `otherwise` aBranch has at most ten (`unknown` is not counted)
     * @param value Value to set for the paths property.
     */
    public void setPaths(@jakarta.annotation.Nullable final java.util.List<BranchPathInput> value) {
        this.backingStore.set("paths", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final BranchStepInputType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the unknown property value. The path taken when the first Condition that does not fail is unknown
     * @param value Value to set for the unknown property.
     */
    public void setUnknown(@jakarta.annotation.Nullable final AutomationPathInput value) {
        this.backingStore.set("unknown", value);
    }
}
