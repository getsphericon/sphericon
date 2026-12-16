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
 * One version of an automation&apos;s definition: what publishing makes it do (ADR 0065)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationVersion implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationVersion} and sets the default values.
     */
    public AutomationVersion() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationVersion}
     */
    @jakarta.annotation.Nonnull
    public static AutomationVersion createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationVersion();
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
     * Gets the exitEvents property value. The Event matchers that end an active enrollment early, as exited. Only an Event thatoccurred once the enrollment began counts; machine opens and clicks never do.
     * @return a {@link java.util.List<AutomationExitMatcher>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationExitMatcher> getExitEvents() {
        return this.backingStore.get("exitEvents");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("exitEvents", (n) -> { this.setExitEvents(n.getCollectionOfObjectValues(AutomationExitMatcher::createFromDiscriminatorValue)); });
        deserializerMap.put("goalEvent", (n) -> { this.setGoalEvent(n.getObjectValue(EventMatcher::createFromDiscriminatorValue)); });
        deserializerMap.put("number", (n) -> { this.setNumber(n.getIntegerValue()); });
        deserializerMap.put("steps", (n) -> { this.setSteps(n.getObjectValue(AutomationPath::createFromDiscriminatorValue)); });
        deserializerMap.put("structuralWarnings", (n) -> { this.setStructuralWarnings(n.getCollectionOfObjectValues(AutomationStructuralWarning::createFromDiscriminatorValue)); });
        deserializerMap.put("trigger", (n) -> { this.setTrigger(n.getObjectValue(AutomationTrigger::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the goalEvent property value. The Event matcher that ends an active enrollment as goal_reached; an Event that matches it andan exit reaches the goal. Null when there is none.
     * @return a {@link EventMatcher}
     */
    @jakarta.annotation.Nullable
    public EventMatcher getGoalEvent() {
        return this.backingStore.get("goalEvent");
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
     * Gets the steps property value. The version&apos;s Steps: its root path
     * @return a {@link AutomationPath}
     */
    @jakarta.annotation.Nullable
    public AutomationPath getSteps() {
        return this.backingStore.get("steps");
    }
    /**
     * Gets the structuralWarnings property value. Structural warnings of this exact definition. A warning alone never blocks Publish.
     * @return a {@link java.util.List<AutomationStructuralWarning>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationStructuralWarning> getStructuralWarnings() {
        return this.backingStore.get("structuralWarnings");
    }
    /**
     * Gets the trigger property value. What enrolls a contact
     * @return a {@link AutomationTrigger}
     */
    @jakarta.annotation.Nullable
    public AutomationTrigger getTrigger() {
        return this.backingStore.get("trigger");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("exitEvents", this.getExitEvents());
        writer.writeObjectValue("goalEvent", this.getGoalEvent());
        writer.writeIntegerValue("number", this.getNumber());
        writer.writeObjectValue("steps", this.getSteps());
        writer.writeCollectionOfObjectValues("structuralWarnings", this.getStructuralWarnings());
        writer.writeObjectValue("trigger", this.getTrigger());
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
     * Sets the exitEvents property value. The Event matchers that end an active enrollment early, as exited. Only an Event thatoccurred once the enrollment began counts; machine opens and clicks never do.
     * @param value Value to set for the exitEvents property.
     */
    public void setExitEvents(@jakarta.annotation.Nullable final java.util.List<AutomationExitMatcher> value) {
        this.backingStore.set("exitEvents", value);
    }
    /**
     * Sets the goalEvent property value. The Event matcher that ends an active enrollment as goal_reached; an Event that matches it andan exit reaches the goal. Null when there is none.
     * @param value Value to set for the goalEvent property.
     */
    public void setGoalEvent(@jakarta.annotation.Nullable final EventMatcher value) {
        this.backingStore.set("goalEvent", value);
    }
    /**
     * Sets the number property value. 1 for the first version, plus one per version after it
     * @param value Value to set for the number property.
     */
    public void setNumber(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("number", value);
    }
    /**
     * Sets the steps property value. The version&apos;s Steps: its root path
     * @param value Value to set for the steps property.
     */
    public void setSteps(@jakarta.annotation.Nullable final AutomationPath value) {
        this.backingStore.set("steps", value);
    }
    /**
     * Sets the structuralWarnings property value. Structural warnings of this exact definition. A warning alone never blocks Publish.
     * @param value Value to set for the structuralWarnings property.
     */
    public void setStructuralWarnings(@jakarta.annotation.Nullable final java.util.List<AutomationStructuralWarning> value) {
        this.backingStore.set("structuralWarnings", value);
    }
    /**
     * Sets the trigger property value. What enrolls a contact
     * @param value Value to set for the trigger property.
     */
    public void setTrigger(@jakarta.annotation.Nullable final AutomationTrigger value) {
        this.backingStore.set("trigger", value);
    }
}
