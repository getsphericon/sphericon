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
/**
 * Request body for creating an automation (always created inactive)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateAutomationInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateAutomationInput} and sets the default values.
     */
    public CreateAutomationInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateAutomationInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateAutomationInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateAutomationInput();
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
     * Gets the exitEvents property value. The Event matchers that end an active enrollment early. They may share an action with thetrigger, with each other and with the goal.
     * @return a {@link java.util.List<AutomationExitMatcherInput>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationExitMatcherInput> getExitEvents() {
        return this.backingStore.get("exitEvents");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("exitEvents", (n) -> { this.setExitEvents(n.getCollectionOfObjectValues(AutomationExitMatcherInput::createFromDiscriminatorValue)); });
        deserializerMap.put("goalEvent", (n) -> { this.setGoalEvent(n.getObjectValue(EventMatcherInput::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("publicName", (n) -> { this.setPublicName(n.getStringValue()); });
        deserializerMap.put("steps", (n) -> { this.setSteps(n.getObjectValue(AutomationPathInput::createFromDiscriminatorValue)); });
        deserializerMap.put("topicId", (n) -> { this.setTopicId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("trigger", (n) -> { this.setTrigger(n.getObjectValue(AutomationTriggerInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the goalEvent property value. The Event matcher that ends an active enrollment as goal_reached; it may share an action withthe trigger and the exits. Null or omitted is none.
     * @return a {@link EventMatcherInput}
     */
    @jakarta.annotation.Nullable
    public EventMatcherInput getGoalEvent() {
        return this.backingStore.get("goalEvent");
    }
    /**
     * Gets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the publicName property value. The name recipients see on their Preference page. Required at Publish if a version sends.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPublicName() {
        return this.backingStore.get("publicName");
    }
    /**
     * Gets the steps property value. The version&apos;s Steps: its root path
     * @return a {@link AutomationPathInput}
     */
    @jakarta.annotation.Nullable
    public AutomationPathInput getSteps() {
        return this.backingStore.get("steps");
    }
    /**
     * Gets the topicId property value. The topic the automation belongs to (ADR 0276): leaving the topic skips the covered email and Telegram sends in every automation in it, and SMS stays channel-wide, so the topic changes nothing there. A matching exit event ends the enrollment. Optional: null or omitted is none, and a topic can be added later. An archived topic cannot be given.
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getTopicId() {
        return this.backingStore.get("topicId");
    }
    /**
     * Gets the trigger property value. What enrolls a contact
     * @return a {@link AutomationTriggerInput}
     */
    @jakarta.annotation.Nullable
    public AutomationTriggerInput getTrigger() {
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
        writer.writeStringValue("name", this.getName());
        writer.writeStringValue("publicName", this.getPublicName());
        writer.writeObjectValue("steps", this.getSteps());
        writer.writeObjectValue("topicId", this.getTopicId());
        writer.writeObjectValue("trigger", this.getTrigger());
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
     * Sets the exitEvents property value. The Event matchers that end an active enrollment early. They may share an action with thetrigger, with each other and with the goal.
     * @param value Value to set for the exitEvents property.
     */
    public void setExitEvents(@jakarta.annotation.Nullable final java.util.List<AutomationExitMatcherInput> value) {
        this.backingStore.set("exitEvents", value);
    }
    /**
     * Sets the goalEvent property value. The Event matcher that ends an active enrollment as goal_reached; it may share an action withthe trigger and the exits. Null or omitted is none.
     * @param value Value to set for the goalEvent property.
     */
    public void setGoalEvent(@jakarta.annotation.Nullable final EventMatcherInput value) {
        this.backingStore.set("goalEvent", value);
    }
    /**
     * Sets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the publicName property value. The name recipients see on their Preference page. Required at Publish if a version sends.
     * @param value Value to set for the publicName property.
     */
    public void setPublicName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("publicName", value);
    }
    /**
     * Sets the steps property value. The version&apos;s Steps: its root path
     * @param value Value to set for the steps property.
     */
    public void setSteps(@jakarta.annotation.Nullable final AutomationPathInput value) {
        this.backingStore.set("steps", value);
    }
    /**
     * Sets the topicId property value. The topic the automation belongs to (ADR 0276): leaving the topic skips the covered email and Telegram sends in every automation in it, and SMS stays channel-wide, so the topic changes nothing there. A matching exit event ends the enrollment. Optional: null or omitted is none, and a topic can be added later. An archived topic cannot be given.
     * @param value Value to set for the topicId property.
     */
    public void setTopicId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("topicId", value);
    }
    /**
     * Sets the trigger property value. What enrolls a contact
     * @param value Value to set for the trigger property.
     */
    public void setTrigger(@jakarta.annotation.Nullable final AutomationTriggerInput value) {
        this.backingStore.set("trigger", value);
    }
}
