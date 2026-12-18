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
 * A Wait for event waits for an Event one of its Event matchers matches, as a request writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AwaitedEventInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AwaitedEventInput} and sets the default values.
     */
    public AwaitedEventInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AwaitedEventInput}
     */
    @jakarta.annotation.Nonnull
    public static AwaitedEventInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AwaitedEventInput();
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
     * Gets the condition property value. The tests the Contact and the Event the Enrollment began with must pass when the Event ishandled, read on the Contact&apos;s live data; false and unknown leave the Enrollment waiting.Omitted, every matching Event arrives.
     * @return a {@link WaitForEventConditionInput}
     */
    @jakarta.annotation.Nullable
    public WaitForEventConditionInput getCondition() {
        return this.backingStore.get("condition");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("condition", (n) -> { this.setCondition(n.getObjectValue(WaitForEventConditionInput::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AwaitedEventInputKind::forValue)); });
        deserializerMap.put("matchers", (n) -> { this.setMatchers(n.getCollectionOfObjectValues(WaitEventMatcherInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link AwaitedEventInputKind}
     */
    @jakarta.annotation.Nullable
    public AwaitedEventInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the matchers property value. The Event matchers it waits for, at least one, none twice: an Event of a matcher&apos;s action whoseproperties pass its filter. A matcher on an action an exit or the goal of the version matcheswith no filter refuses the save, naming the Step: that Event would end the enrollment, nevertake `arrived`.
     * @return a {@link java.util.List<WaitEventMatcherInput>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<WaitEventMatcherInput> getMatchers() {
        return this.backingStore.get("matchers");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("condition", this.getCondition());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeCollectionOfObjectValues("matchers", this.getMatchers());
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
     * Sets the condition property value. The tests the Contact and the Event the Enrollment began with must pass when the Event ishandled, read on the Contact&apos;s live data; false and unknown leave the Enrollment waiting.Omitted, every matching Event arrives.
     * @param value Value to set for the condition property.
     */
    public void setCondition(@jakarta.annotation.Nullable final WaitForEventConditionInput value) {
        this.backingStore.set("condition", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final AwaitedEventInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the matchers property value. The Event matchers it waits for, at least one, none twice: an Event of a matcher&apos;s action whoseproperties pass its filter. A matcher on an action an exit or the goal of the version matcheswith no filter refuses the save, naming the Step: that Event would end the enrollment, nevertake `arrived`.
     * @param value Value to set for the matchers property.
     */
    public void setMatchers(@jakarta.annotation.Nullable final java.util.List<WaitEventMatcherInput> value) {
        this.backingStore.set("matchers", value);
    }
}
