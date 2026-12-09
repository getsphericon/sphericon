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
 * A Wait for event, as a request writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WaitForEventStepInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WaitForEventStepInput} and sets the default values.
     */
    public WaitForEventStepInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WaitForEventStepInput}
     */
    @jakarta.annotation.Nonnull
    public static WaitForEventStepInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WaitForEventStepInput();
    }
    /**
     * Gets the arrived property value. The path taken when what the Step awaits arrives in time
     * @return a {@link AutomationPathInput}
     */
    @jakarta.annotation.Nullable
    public AutomationPathInput getArrived() {
        return this.backingStore.get("arrived");
    }
    /**
     * Gets the awaits property value. What the Step waits for
     * @return a {@link WaitForEventAwaitsInput}
     */
    @jakarta.annotation.Nullable
    public WaitForEventAwaitsInput getAwaits() {
        return this.backingStore.get("awaits");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("arrived", (n) -> { this.setArrived(n.getObjectValue(AutomationPathInput::createFromDiscriminatorValue)); });
        deserializerMap.put("awaits", (n) -> { this.setAwaits(n.getObjectValue(WaitForEventAwaitsInput::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("timedOut", (n) -> { this.setTimedOut(n.getObjectValue(AutomationPathInput::createFromDiscriminatorValue)); });
        deserializerMap.put("timeoutSeconds", (n) -> { this.setTimeoutSeconds(n.getIntegerValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(WaitForEventStepInputType::forValue)); });
        deserializerMap.put("unknown", (n) -> { this.setUnknown(n.getObjectValue(AutomationPathInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The Step&apos;s id; omitted, the Step is given one. A Step saved before keeps its name: send itsid back, since a save that gives a name another Step id of the Automation holds, in anyversion, is refused, naming the Step.
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the name property value. The Step&apos;s name, fixed when it is created: a save that renames the Step, or gives two Wait forevent Steps of the Automation the same name, is refused, naming the Step
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the timedOut property value. The path taken when the timeout passes first
     * @return a {@link AutomationPathInput}
     */
    @jakarta.annotation.Nullable
    public AutomationPathInput getTimedOut() {
        return this.backingStore.get("timedOut");
    }
    /**
     * Gets the timeoutSeconds property value. How long the Step waits, in seconds, as a wait&apos;s delay is: at least one
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getTimeoutSeconds() {
        return this.backingStore.get("timeoutSeconds");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link WaitForEventStepInputType}
     */
    @jakarta.annotation.Nullable
    public WaitForEventStepInputType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the unknown property value. The path taken when the Step waits for an open or a click (`message`) and cannot know whetherone happened. Publish refuses a Wait for event on a message without it, and a save refuses iton a Wait for event on an Event.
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
        writer.writeObjectValue("arrived", this.getArrived());
        writer.writeObjectValue("awaits", this.getAwaits());
        writer.writeUUIDValue("id", this.getId());
        writer.writeStringValue("name", this.getName());
        writer.writeObjectValue("timedOut", this.getTimedOut());
        writer.writeIntegerValue("timeoutSeconds", this.getTimeoutSeconds());
        writer.writeEnumValue("type", this.getType());
        writer.writeObjectValue("unknown", this.getUnknown());
    }
    /**
     * Sets the arrived property value. The path taken when what the Step awaits arrives in time
     * @param value Value to set for the arrived property.
     */
    public void setArrived(@jakarta.annotation.Nullable final AutomationPathInput value) {
        this.backingStore.set("arrived", value);
    }
    /**
     * Sets the awaits property value. What the Step waits for
     * @param value Value to set for the awaits property.
     */
    public void setAwaits(@jakarta.annotation.Nullable final WaitForEventAwaitsInput value) {
        this.backingStore.set("awaits", value);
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
     * Sets the id property value. The Step&apos;s id; omitted, the Step is given one. A Step saved before keeps its name: send itsid back, since a save that gives a name another Step id of the Automation holds, in anyversion, is refused, naming the Step.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the name property value. The Step&apos;s name, fixed when it is created: a save that renames the Step, or gives two Wait forevent Steps of the Automation the same name, is refused, naming the Step
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the timedOut property value. The path taken when the timeout passes first
     * @param value Value to set for the timedOut property.
     */
    public void setTimedOut(@jakarta.annotation.Nullable final AutomationPathInput value) {
        this.backingStore.set("timedOut", value);
    }
    /**
     * Sets the timeoutSeconds property value. How long the Step waits, in seconds, as a wait&apos;s delay is: at least one
     * @param value Value to set for the timeoutSeconds property.
     */
    public void setTimeoutSeconds(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("timeoutSeconds", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final WaitForEventStepInputType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the unknown property value. The path taken when the Step waits for an open or a click (`message`) and cannot know whetherone happened. Publish refuses a Wait for event on a message without it, and a save refuses iton a Wait for event on an Event.
     * @param value Value to set for the unknown property.
     */
    public void setUnknown(@jakarta.annotation.Nullable final AutomationPathInput value) {
        this.backingStore.set("unknown", value);
    }
}
