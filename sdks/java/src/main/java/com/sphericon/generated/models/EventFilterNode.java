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
 * Composed type wrapper for classes {@link EventFilter}, {@link FilterPropertyLeaf}, {@link SentByLeaf}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventFilterNode implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventFilterNode} and sets the default values.
     */
    public EventFilterNode() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventFilterNode}
     */
    @jakarta.annotation.Nonnull
    public static EventFilterNode createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final EventFilterNode result = new EventFilterNode();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("group".equalsIgnoreCase(mappingValue)) {
                result.setEventFilter(new EventFilter());
            } else if ("property".equalsIgnoreCase(mappingValue)) {
                result.setFilterPropertyLeaf(new FilterPropertyLeaf());
            } else if ("sentBy".equalsIgnoreCase(mappingValue)) {
                result.setSentByLeaf(new SentByLeaf());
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
     * Gets the EventFilter property value. Composed type representation for type {@link EventFilter}
     * @return a {@link EventFilter}
     */
    @jakarta.annotation.Nullable
    public EventFilter getEventFilter() {
        return this.backingStore.get("eventFilter");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getEventFilter() != null) {
            return this.getEventFilter().getFieldDeserializers();
        } else if (this.getFilterPropertyLeaf() != null) {
            return this.getFilterPropertyLeaf().getFieldDeserializers();
        } else if (this.getSentByLeaf() != null) {
            return this.getSentByLeaf().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the FilterPropertyLeaf property value. Composed type representation for type {@link FilterPropertyLeaf}
     * @return a {@link FilterPropertyLeaf}
     */
    @jakarta.annotation.Nullable
    public FilterPropertyLeaf getFilterPropertyLeaf() {
        return this.backingStore.get("filterPropertyLeaf");
    }
    /**
     * Gets the SentByLeaf property value. Composed type representation for type {@link SentByLeaf}
     * @return a {@link SentByLeaf}
     */
    @jakarta.annotation.Nullable
    public SentByLeaf getSentByLeaf() {
        return this.backingStore.get("sentByLeaf");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getEventFilter() != null) {
            writer.writeObjectValue(null, this.getEventFilter());
        } else if (this.getFilterPropertyLeaf() != null) {
            writer.writeObjectValue(null, this.getFilterPropertyLeaf());
        } else if (this.getSentByLeaf() != null) {
            writer.writeObjectValue(null, this.getSentByLeaf());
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
     * Sets the EventFilter property value. Composed type representation for type {@link EventFilter}
     * @param value Value to set for the EventFilter property.
     */
    public void setEventFilter(@jakarta.annotation.Nullable final EventFilter value) {
        this.backingStore.set("eventFilter", value);
    }
    /**
     * Sets the FilterPropertyLeaf property value. Composed type representation for type {@link FilterPropertyLeaf}
     * @param value Value to set for the FilterPropertyLeaf property.
     */
    public void setFilterPropertyLeaf(@jakarta.annotation.Nullable final FilterPropertyLeaf value) {
        this.backingStore.set("filterPropertyLeaf", value);
    }
    /**
     * Sets the SentByLeaf property value. Composed type representation for type {@link SentByLeaf}
     * @param value Value to set for the SentByLeaf property.
     */
    public void setSentByLeaf(@jakarta.annotation.Nullable final SentByLeaf value) {
        this.backingStore.set("sentByLeaf", value);
    }
}
