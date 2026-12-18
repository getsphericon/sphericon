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
 * One version of a Rule&apos;s definition (ADR 0065): its Trigger events, Condition and Actions
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RuleVersion implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RuleVersion} and sets the default values.
     */
    public RuleVersion() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RuleVersion}
     */
    @jakarta.annotation.Nonnull
    public static RuleVersion createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new RuleVersion();
    }
    /**
     * Gets the actions property value. The Rule&apos;s ordered Actions
     * @return a {@link java.util.List<RuleAction>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<RuleAction> getActions() {
        return this.backingStore.get("actions");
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
     * Gets the condition property value. The Contact must match this condition for the Rule to fire; an empty group matches every Contact
     * @return a {@link RuleCondition}
     */
    @jakarta.annotation.Nullable
    public RuleCondition getCondition() {
        return this.backingStore.get("condition");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("actions", (n) -> { this.setActions(n.getCollectionOfObjectValues(RuleAction::createFromDiscriminatorValue)); });
        deserializerMap.put("condition", (n) -> { this.setCondition(n.getObjectValue(RuleCondition::createFromDiscriminatorValue)); });
        deserializerMap.put("number", (n) -> { this.setNumber(n.getIntegerValue()); });
        deserializerMap.put("triggerEvents", (n) -> { this.setTriggerEvents(n.getCollectionOfObjectValues(RuleTriggerEvent::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the number property value. 1 for the first version, plus one per version after it
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getNumber() {
        return this.backingStore.get("number");
    }
    /**
     * Gets the triggerEvents property value. The Event actions that make the Rule fire; any one of them does
     * @return a {@link java.util.List<RuleTriggerEvent>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<RuleTriggerEvent> getTriggerEvents() {
        return this.backingStore.get("triggerEvents");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("actions", this.getActions());
        writer.writeObjectValue("condition", this.getCondition());
        writer.writeIntegerValue("number", this.getNumber());
        writer.writeCollectionOfObjectValues("triggerEvents", this.getTriggerEvents());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the actions property value. The Rule&apos;s ordered Actions
     * @param value Value to set for the actions property.
     */
    public void setActions(@jakarta.annotation.Nullable final java.util.List<RuleAction> value) {
        this.backingStore.set("actions", value);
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
     * Sets the condition property value. The Contact must match this condition for the Rule to fire; an empty group matches every Contact
     * @param value Value to set for the condition property.
     */
    public void setCondition(@jakarta.annotation.Nullable final RuleCondition value) {
        this.backingStore.set("condition", value);
    }
    /**
     * Sets the number property value. 1 for the first version, plus one per version after it
     * @param value Value to set for the number property.
     */
    public void setNumber(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("number", value);
    }
    /**
     * Sets the triggerEvents property value. The Event actions that make the Rule fire; any one of them does
     * @param value Value to set for the triggerEvents property.
     */
    public void setTriggerEvents(@jakarta.annotation.Nullable final java.util.List<RuleTriggerEvent> value) {
        this.backingStore.set("triggerEvents", value);
    }
}
