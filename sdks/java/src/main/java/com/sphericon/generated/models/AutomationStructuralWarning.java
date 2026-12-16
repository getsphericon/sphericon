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
 * Advice computed from this version&apos;s definition. A warning alone never blocks Publish.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationStructuralWarning implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationStructuralWarning} and sets the default values.
     */
    public AutomationStructuralWarning() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationStructuralWarning}
     */
    @jakarta.annotation.Nonnull
    public static AutomationStructuralWarning createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationStructuralWarning();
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
     * Gets the code property value. The structure that was found
     * @return a {@link AutomationStructuralWarningCode}
     */
    @jakarta.annotation.Nullable
    public AutomationStructuralWarningCode getCode() {
        return this.backingStore.get("code");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("code", (n) -> { this.setCode(n.getEnumValue(AutomationStructuralWarningCode::forValue)); });
        deserializerMap.put("setting", (n) -> { this.setSetting(n.getEnumValue(AutomationWarningSetting::forValue)); });
        deserializerMap.put("stepId", (n) -> { this.setStepId(n.getUUIDValue()); });
        return deserializerMap;
    }
    /**
     * Gets the setting property value. The setting to review, when the warning refers to a setting
     * @return a {@link AutomationWarningSetting}
     */
    @jakarta.annotation.Nullable
    public AutomationWarningSetting getSetting() {
        return this.backingStore.get("setting");
    }
    /**
     * Gets the stepId property value. The Step to review, when the warning refers to a Step
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getStepId() {
        return this.backingStore.get("stepId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("code", this.getCode());
        writer.writeEnumValue("setting", this.getSetting());
        writer.writeUUIDValue("stepId", this.getStepId());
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
     * Sets the code property value. The structure that was found
     * @param value Value to set for the code property.
     */
    public void setCode(@jakarta.annotation.Nullable final AutomationStructuralWarningCode value) {
        this.backingStore.set("code", value);
    }
    /**
     * Sets the setting property value. The setting to review, when the warning refers to a setting
     * @param value Value to set for the setting property.
     */
    public void setSetting(@jakarta.annotation.Nullable final AutomationWarningSetting value) {
        this.backingStore.set("setting", value);
    }
    /**
     * Sets the stepId property value. The Step to review, when the warning refers to a Step
     * @param value Value to set for the stepId property.
     */
    public void setStepId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("stepId", value);
    }
}
