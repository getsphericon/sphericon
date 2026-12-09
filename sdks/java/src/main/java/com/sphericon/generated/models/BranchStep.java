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
 * A Step that sends each Enrollment down the first of its paths whose Condition holds, on theContact&apos;s live data when the Enrollment reaches it (ADR 0124), and down `otherwise` when nonedoes. A Condition that is unknown for the Contact (an engagement count of a Destination that isnot tracked, ADR 0123, or a test of the Enrollment&apos;s own message that cannot be known, ADR 0122)before any holds sends it down `unknown`. The paths rejoin at the Stepafter the Branch.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BranchStep implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BranchStep} and sets the default values.
     */
    public BranchStep() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BranchStep}
     */
    @jakarta.annotation.Nonnull
    public static BranchStep createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new BranchStep();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("otherwise", (n) -> { this.setOtherwise(n.getObjectValue(AutomationPath::createFromDiscriminatorValue)); });
        deserializerMap.put("paths", (n) -> { this.setPaths(n.getCollectionOfObjectValues(BranchPath::createFromDiscriminatorValue)); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(BranchStepType::forValue)); });
        deserializerMap.put("unknown", (n) -> { this.setUnknown(n.getObjectValue(AutomationPath::createFromDiscriminatorValue)); });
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
     * Gets the otherwise property value. The path taken when no Condition holds
     * @return a {@link AutomationPath}
     */
    @jakarta.annotation.Nullable
    public AutomationPath getOtherwise() {
        return this.backingStore.get("otherwise");
    }
    /**
     * Gets the paths property value. The paths, in the order their Conditions are tested
     * @return a {@link java.util.List<BranchPath>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<BranchPath> getPaths() {
        return this.backingStore.get("paths");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link BranchStepType}
     */
    @jakarta.annotation.Nullable
    public BranchStepType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the unknown property value. The path taken when the first Condition that does not fail is unknown; present only on aBranch whose Conditions can be unknown
     * @return a {@link AutomationPath}
     */
    @jakarta.annotation.Nullable
    public AutomationPath getUnknown() {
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
     * Sets the id property value. The Step&apos;s id
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the otherwise property value. The path taken when no Condition holds
     * @param value Value to set for the otherwise property.
     */
    public void setOtherwise(@jakarta.annotation.Nullable final AutomationPath value) {
        this.backingStore.set("otherwise", value);
    }
    /**
     * Sets the paths property value. The paths, in the order their Conditions are tested
     * @param value Value to set for the paths property.
     */
    public void setPaths(@jakarta.annotation.Nullable final java.util.List<BranchPath> value) {
        this.backingStore.set("paths", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final BranchStepType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the unknown property value. The path taken when the first Condition that does not fail is unknown; present only on aBranch whose Conditions can be unknown
     * @param value Value to set for the unknown property.
     */
    public void setUnknown(@jakarta.annotation.Nullable final AutomationPath value) {
        this.backingStore.set("unknown", value);
    }
}
