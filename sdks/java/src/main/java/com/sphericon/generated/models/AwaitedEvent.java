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
 * A Wait for event waits for an Event one of its Event matchers matches, on the Contact itsCondition, if any, holds for (ADR 0124, ADR 0180)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AwaitedEvent implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AwaitedEvent} and sets the default values.
     */
    public AwaitedEvent() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AwaitedEvent}
     */
    @jakarta.annotation.Nonnull
    public static AwaitedEvent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AwaitedEvent();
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
     * Gets the condition property value. The tests the Contact and the Event the Enrollment began with must pass when the Event ishandled; absent, every matching Event arrives
     * @return a {@link WaitForEventCondition}
     */
    @jakarta.annotation.Nullable
    public WaitForEventCondition getCondition() {
        return this.backingStore.get("condition");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("condition", (n) -> { this.setCondition(n.getObjectValue(WaitForEventCondition::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AwaitedEventKind::forValue)); });
        deserializerMap.put("matchers", (n) -> { this.setMatchers(n.getCollectionOfObjectValues(WaitEventMatcher::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link AwaitedEventKind}
     */
    @jakarta.annotation.Nullable
    public AwaitedEventKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the matchers property value. The Event matchers it waits for: an Event of a matcher&apos;s action whose properties pass itsfilter
     * @return a {@link java.util.List<WaitEventMatcher>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<WaitEventMatcher> getMatchers() {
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
     * Sets the condition property value. The tests the Contact and the Event the Enrollment began with must pass when the Event ishandled; absent, every matching Event arrives
     * @param value Value to set for the condition property.
     */
    public void setCondition(@jakarta.annotation.Nullable final WaitForEventCondition value) {
        this.backingStore.set("condition", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final AwaitedEventKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the matchers property value. The Event matchers it waits for: an Event of a matcher&apos;s action whose properties pass itsfilter
     * @param value Value to set for the matchers property.
     */
    public void setMatchers(@jakarta.annotation.Nullable final java.util.List<WaitEventMatcher> value) {
        this.backingStore.set("matchers", value);
    }
}
