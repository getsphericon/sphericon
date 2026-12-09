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
 * A Step that holds the Enrollment until what it awaits arrives or its timeout passes (ADR0124), then takes `arrived` or `timedOut`, or `unknown` when it waits for an open or a clickthat it cannot know of; the paths rejoin at the Step after it. An Event counts when one of itsmatchers matches it, its Condition, if any, holds for the Contact, and it is the Contact&apos;s,occurred at or after the moment the Enrollment reached the Step and no later than the timeout, andis neither a machine open or click, loaded history nor the Event thatbegan the Enrollment. One that occurred within the window but was recorded late is taken at thetimeout. An Event an exit or the goal matches ends the Enrollment instead.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WaitForEventStep implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WaitForEventStep} and sets the default values.
     */
    public WaitForEventStep() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WaitForEventStep}
     */
    @jakarta.annotation.Nonnull
    public static WaitForEventStep createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WaitForEventStep();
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
     * Gets the arrived property value. The path taken when what the Step awaits arrives in time
     * @return a {@link AutomationPath}
     */
    @jakarta.annotation.Nullable
    public AutomationPath getArrived() {
        return this.backingStore.get("arrived");
    }
    /**
     * Gets the awaits property value. What the Step waits for
     * @return a {@link WaitForEventAwaits}
     */
    @jakarta.annotation.Nullable
    public WaitForEventAwaits getAwaits() {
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
        deserializerMap.put("arrived", (n) -> { this.setArrived(n.getObjectValue(AutomationPath::createFromDiscriminatorValue)); });
        deserializerMap.put("awaits", (n) -> { this.setAwaits(n.getObjectValue(WaitForEventAwaits::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("timedOut", (n) -> { this.setTimedOut(n.getObjectValue(AutomationPath::createFromDiscriminatorValue)); });
        deserializerMap.put("timeoutSeconds", (n) -> { this.setTimeoutSeconds(n.getIntegerValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(WaitForEventStepType::forValue)); });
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
     * Gets the name property value. The Step&apos;s name, fixed when it is created
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the timedOut property value. The path taken when the timeout passes first
     * @return a {@link AutomationPath}
     */
    @jakarta.annotation.Nullable
    public AutomationPath getTimedOut() {
        return this.backingStore.get("timedOut");
    }
    /**
     * Gets the timeoutSeconds property value. How long the Step waits, in seconds from the moment the Enrollment reaches it
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getTimeoutSeconds() {
        return this.backingStore.get("timeoutSeconds");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link WaitForEventStepType}
     */
    @jakarta.annotation.Nullable
    public WaitForEventStepType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the unknown property value. The path taken when the Step waits for an open or a click (`message`) and cannot know whetherone happened; never present when it waits for an Event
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
        writer.writeObjectValue("arrived", this.getArrived());
        writer.writeObjectValue("awaits", this.getAwaits());
        writer.writeUUIDValue("id", this.getId());
        writer.writeStringValue("name", this.getName());
        writer.writeObjectValue("timedOut", this.getTimedOut());
        writer.writeIntegerValue("timeoutSeconds", this.getTimeoutSeconds());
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
     * Sets the arrived property value. The path taken when what the Step awaits arrives in time
     * @param value Value to set for the arrived property.
     */
    public void setArrived(@jakarta.annotation.Nullable final AutomationPath value) {
        this.backingStore.set("arrived", value);
    }
    /**
     * Sets the awaits property value. What the Step waits for
     * @param value Value to set for the awaits property.
     */
    public void setAwaits(@jakarta.annotation.Nullable final WaitForEventAwaits value) {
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
     * Sets the id property value. The Step&apos;s id
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the name property value. The Step&apos;s name, fixed when it is created
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the timedOut property value. The path taken when the timeout passes first
     * @param value Value to set for the timedOut property.
     */
    public void setTimedOut(@jakarta.annotation.Nullable final AutomationPath value) {
        this.backingStore.set("timedOut", value);
    }
    /**
     * Sets the timeoutSeconds property value. How long the Step waits, in seconds from the moment the Enrollment reaches it
     * @param value Value to set for the timeoutSeconds property.
     */
    public void setTimeoutSeconds(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("timeoutSeconds", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final WaitForEventStepType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the unknown property value. The path taken when the Step waits for an open or a click (`message`) and cannot know whetherone happened; never present when it waits for an Event
     * @param value Value to set for the unknown property.
     */
    public void setUnknown(@jakarta.annotation.Nullable final AutomationPath value) {
        this.backingStore.set("unknown", value);
    }
}
