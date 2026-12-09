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
 * A Wait for event&apos;s Condition (ADR 0124, ADR 0180): the tree of tests the Contact, on its livedata when the awaited Event is handled, and the Event the Enrollment began with match. An Eventits matcher matches arrives only when the Condition holds; false and unknown leave theEnrollment waiting.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WaitForEventConditionInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WaitForEventConditionInput} and sets the default values.
     */
    public WaitForEventConditionInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WaitForEventConditionInput}
     */
    @jakarta.annotation.Nonnull
    public static WaitForEventConditionInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WaitForEventConditionInput();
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
     * Gets the combinator property value. How the entries combine
     * @return a {@link ConditionCombinator}
     */
    @jakarta.annotation.Nullable
    public ConditionCombinator getCombinator() {
        return this.backingStore.get("combinator");
    }
    /**
     * Gets the entries property value. The group&apos;s tests and nested groups
     * @return a {@link java.util.List<WaitForEventConditionNodeInput>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<WaitForEventConditionNodeInput> getEntries() {
        return this.backingStore.get("entries");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("combinator", (n) -> { this.setCombinator(n.getEnumValue(ConditionCombinator::forValue)); });
        deserializerMap.put("entries", (n) -> { this.setEntries(n.getCollectionOfObjectValues(WaitForEventConditionNodeInput::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(WaitForEventConditionInputKind::forValue)); });
        deserializerMap.put("not", (n) -> { this.setNot(n.getBooleanValue()); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link WaitForEventConditionInputKind}
     */
    @jakarta.annotation.Nullable
    public WaitForEventConditionInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the not property value. Negate the whole group
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getNot() {
        return this.backingStore.get("not");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("combinator", this.getCombinator());
        writer.writeCollectionOfObjectValues("entries", this.getEntries());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeBooleanValue("not", this.getNot());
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
     * Sets the combinator property value. How the entries combine
     * @param value Value to set for the combinator property.
     */
    public void setCombinator(@jakarta.annotation.Nullable final ConditionCombinator value) {
        this.backingStore.set("combinator", value);
    }
    /**
     * Sets the entries property value. The group&apos;s tests and nested groups
     * @param value Value to set for the entries property.
     */
    public void setEntries(@jakarta.annotation.Nullable final java.util.List<WaitForEventConditionNodeInput> value) {
        this.backingStore.set("entries", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final WaitForEventConditionInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the not property value. Negate the whole group
     * @param value Value to set for the not property.
     */
    public void setNot(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("not", value);
    }
}
