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
 * Request body for updating a Rule. The name is the Rule&apos;s own; the Trigger events, condition and Actions write the draft, and the ones left out keep the draft&apos;s, else the live version&apos;s.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UpdateRuleInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link UpdateRuleInput} and sets the default values.
     */
    public UpdateRuleInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link UpdateRuleInput}
     */
    @jakarta.annotation.Nonnull
    public static UpdateRuleInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new UpdateRuleInput();
    }
    /**
     * Gets the actions property value. The Actions to run, in order
     * @return a {@link java.util.List<RuleActionInput>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<RuleActionInput> getActions() {
        return this.backingStore.get("actions");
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
     * Gets the condition property value. A Rule&apos;s Condition: the tree of tests the Contact and the Event that fired the Rule match
     * @return a {@link RuleConditionInput}
     */
    @jakarta.annotation.Nullable
    public RuleConditionInput getCondition() {
        return this.backingStore.get("condition");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("actions", (n) -> { this.setActions(n.getCollectionOfObjectValues(RuleActionInput::createFromDiscriminatorValue)); });
        deserializerMap.put("condition", (n) -> { this.setCondition(n.getObjectValue(RuleConditionInput::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("triggerEvents", (n) -> { this.setTriggerEvents(n.getCollectionOfPrimitiveValues(String.class)); });
        return deserializerMap;
    }
    /**
     * Gets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (422).
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the revision property value. The rule&apos;s `revision` the edit was made on (ADR 0119): the one it was read with
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
    }
    /**
     * Gets the triggerEvents property value. The Event actions that make the Rule fire; at least one
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getTriggerEvents() {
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
        writer.writeStringValue("name", this.getName());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeCollectionOfPrimitiveValues("triggerEvents", this.getTriggerEvents());
    }
    /**
     * Sets the actions property value. The Actions to run, in order
     * @param value Value to set for the actions property.
     */
    public void setActions(@jakarta.annotation.Nullable final java.util.List<RuleActionInput> value) {
        this.backingStore.set("actions", value);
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
     * Sets the condition property value. A Rule&apos;s Condition: the tree of tests the Contact and the Event that fired the Rule match
     * @param value Value to set for the condition property.
     */
    public void setCondition(@jakarta.annotation.Nullable final RuleConditionInput value) {
        this.backingStore.set("condition", value);
    }
    /**
     * Sets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (422).
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the revision property value. The rule&apos;s `revision` the edit was made on (ADR 0119): the one it was read with
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the triggerEvents property value. The Event actions that make the Rule fire; at least one
     * @param value Value to set for the triggerEvents property.
     */
    public void setTriggerEvents(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("triggerEvents", value);
    }
}
