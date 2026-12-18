package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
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
 * Composed type wrapper for classes {@link DateTriggerInput}, {@link EventTriggerInput}, {@link SegmentTriggerInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationTriggerInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationTriggerInput} and sets the default values.
     */
    public AutomationTriggerInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationTriggerInput}
     */
    @jakarta.annotation.Nonnull
    public static AutomationTriggerInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final AutomationTriggerInput result = new AutomationTriggerInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("date".equalsIgnoreCase(mappingValue)) {
                result.setDateTriggerInput(new DateTriggerInput());
            } else if ("event".equalsIgnoreCase(mappingValue)) {
                result.setEventTriggerInput(new EventTriggerInput());
            } else if ("segment".equalsIgnoreCase(mappingValue)) {
                result.setSegmentTriggerInput(new SegmentTriggerInput());
            }
        }
        return result;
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
     * Gets the DateTriggerInput property value. Composed type representation for type {@link DateTriggerInput}
     * @return a {@link DateTriggerInput}
     */
    @jakarta.annotation.Nullable
    public DateTriggerInput getDateTriggerInput() {
        return this.backingStore.get("dateTriggerInput");
    }
    /**
     * Gets the EventTriggerInput property value. Composed type representation for type {@link EventTriggerInput}
     * @return a {@link EventTriggerInput}
     */
    @jakarta.annotation.Nullable
    public EventTriggerInput getEventTriggerInput() {
        return this.backingStore.get("eventTriggerInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getDateTriggerInput() != null) {
            return this.getDateTriggerInput().getFieldDeserializers();
        } else if (this.getEventTriggerInput() != null) {
            return this.getEventTriggerInput().getFieldDeserializers();
        } else if (this.getSegmentTriggerInput() != null) {
            return this.getSegmentTriggerInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the SegmentTriggerInput property value. Composed type representation for type {@link SegmentTriggerInput}
     * @return a {@link SegmentTriggerInput}
     */
    @jakarta.annotation.Nullable
    public SegmentTriggerInput getSegmentTriggerInput() {
        return this.backingStore.get("segmentTriggerInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getDateTriggerInput() != null) {
            writer.writeObjectValue(null, this.getDateTriggerInput());
        } else if (this.getEventTriggerInput() != null) {
            writer.writeObjectValue(null, this.getEventTriggerInput());
        } else if (this.getSegmentTriggerInput() != null) {
            writer.writeObjectValue(null, this.getSegmentTriggerInput());
        }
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
     * Sets the DateTriggerInput property value. Composed type representation for type {@link DateTriggerInput}
     * @param value Value to set for the DateTriggerInput property.
     */
    public void setDateTriggerInput(@jakarta.annotation.Nullable final DateTriggerInput value) {
        this.backingStore.set("dateTriggerInput", value);
    }
    /**
     * Sets the EventTriggerInput property value. Composed type representation for type {@link EventTriggerInput}
     * @param value Value to set for the EventTriggerInput property.
     */
    public void setEventTriggerInput(@jakarta.annotation.Nullable final EventTriggerInput value) {
        this.backingStore.set("eventTriggerInput", value);
    }
    /**
     * Sets the SegmentTriggerInput property value. Composed type representation for type {@link SegmentTriggerInput}
     * @param value Value to set for the SegmentTriggerInput property.
     */
    public void setSegmentTriggerInput(@jakarta.annotation.Nullable final SegmentTriggerInput value) {
        this.backingStore.set("segmentTriggerInput", value);
    }
}
