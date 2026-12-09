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
 * A path of a Branch, as a request writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BranchPathInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BranchPathInput} and sets the default values.
     */
    public BranchPathInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BranchPathInput}
     */
    @jakarta.annotation.Nonnull
    public static BranchPathInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new BranchPathInput();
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
     * Gets the condition property value. The Condition an Enrollment takes the path on, when no path above it is taken. A pathwithout a test refuses the save, naming the Branch.
     * @return a {@link BranchConditionInput}
     */
    @jakarta.annotation.Nullable
    public BranchConditionInput getCondition() {
        return this.backingStore.get("condition");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("condition", (n) -> { this.setCondition(n.getObjectValue(BranchConditionInput::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("steps", (n) -> { this.setSteps(n.getCollectionOfObjectValues(PathStepInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The path&apos;s id; omitted, the path is given one
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the steps property value. The path&apos;s Steps, in order; none goes on to the Step after the Branch
     * @return a {@link java.util.List<PathStepInput>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<PathStepInput> getSteps() {
        return this.backingStore.get("steps");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("condition", this.getCondition());
        writer.writeUUIDValue("id", this.getId());
        writer.writeCollectionOfObjectValues("steps", this.getSteps());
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
     * Sets the condition property value. The Condition an Enrollment takes the path on, when no path above it is taken. A pathwithout a test refuses the save, naming the Branch.
     * @param value Value to set for the condition property.
     */
    public void setCondition(@jakarta.annotation.Nullable final BranchConditionInput value) {
        this.backingStore.set("condition", value);
    }
    /**
     * Sets the id property value. The path&apos;s id; omitted, the path is given one
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the steps property value. The path&apos;s Steps, in order; none goes on to the Step after the Branch
     * @param value Value to set for the steps property.
     */
    public void setSteps(@jakarta.annotation.Nullable final java.util.List<PathStepInput> value) {
        this.backingStore.set("steps", value);
    }
}
