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
 * Composed type wrapper for classes {@link DateTrigger}, {@link EventTrigger}, {@link SegmentTrigger}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationTrigger implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationTrigger} and sets the default values.
     */
    public AutomationTrigger() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationTrigger}
     */
    @jakarta.annotation.Nonnull
    public static AutomationTrigger createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final AutomationTrigger result = new AutomationTrigger();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("date".equalsIgnoreCase(mappingValue)) {
                result.setDateTrigger(new DateTrigger());
            } else if ("event".equalsIgnoreCase(mappingValue)) {
                result.setEventTrigger(new EventTrigger());
            } else if ("segment".equalsIgnoreCase(mappingValue)) {
                result.setSegmentTrigger(new SegmentTrigger());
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
     * Gets the DateTrigger property value. Composed type representation for type {@link DateTrigger}
     * @return a {@link DateTrigger}
     */
    @jakarta.annotation.Nullable
    public DateTrigger getDateTrigger() {
        return this.backingStore.get("dateTrigger");
    }
    /**
     * Gets the EventTrigger property value. Composed type representation for type {@link EventTrigger}
     * @return a {@link EventTrigger}
     */
    @jakarta.annotation.Nullable
    public EventTrigger getEventTrigger() {
        return this.backingStore.get("eventTrigger");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getDateTrigger() != null) {
            return this.getDateTrigger().getFieldDeserializers();
        } else if (this.getEventTrigger() != null) {
            return this.getEventTrigger().getFieldDeserializers();
        } else if (this.getSegmentTrigger() != null) {
            return this.getSegmentTrigger().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the SegmentTrigger property value. Composed type representation for type {@link SegmentTrigger}
     * @return a {@link SegmentTrigger}
     */
    @jakarta.annotation.Nullable
    public SegmentTrigger getSegmentTrigger() {
        return this.backingStore.get("segmentTrigger");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getDateTrigger() != null) {
            writer.writeObjectValue(null, this.getDateTrigger());
        } else if (this.getEventTrigger() != null) {
            writer.writeObjectValue(null, this.getEventTrigger());
        } else if (this.getSegmentTrigger() != null) {
            writer.writeObjectValue(null, this.getSegmentTrigger());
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
     * Sets the DateTrigger property value. Composed type representation for type {@link DateTrigger}
     * @param value Value to set for the DateTrigger property.
     */
    public void setDateTrigger(@jakarta.annotation.Nullable final DateTrigger value) {
        this.backingStore.set("dateTrigger", value);
    }
    /**
     * Sets the EventTrigger property value. Composed type representation for type {@link EventTrigger}
     * @param value Value to set for the EventTrigger property.
     */
    public void setEventTrigger(@jakarta.annotation.Nullable final EventTrigger value) {
        this.backingStore.set("eventTrigger", value);
    }
    /**
     * Sets the SegmentTrigger property value. Composed type representation for type {@link SegmentTrigger}
     * @param value Value to set for the SegmentTrigger property.
     */
    public void setSegmentTrigger(@jakarta.annotation.Nullable final SegmentTrigger value) {
        this.backingStore.set("segmentTrigger", value);
    }
}
