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
 * Composed type wrapper for classes {@link EventFilterInput}, {@link FilterPropertyLeafInput}, {@link SentByLeafInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventFilterNodeInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventFilterNodeInput} and sets the default values.
     */
    public EventFilterNodeInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventFilterNodeInput}
     */
    @jakarta.annotation.Nonnull
    public static EventFilterNodeInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final EventFilterNodeInput result = new EventFilterNodeInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("group".equalsIgnoreCase(mappingValue)) {
                result.setEventFilterInput(new EventFilterInput());
            } else if ("property".equalsIgnoreCase(mappingValue)) {
                result.setFilterPropertyLeafInput(new FilterPropertyLeafInput());
            } else if ("sentBy".equalsIgnoreCase(mappingValue)) {
                result.setSentByLeafInput(new SentByLeafInput());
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
     * Gets the EventFilterInput property value. Composed type representation for type {@link EventFilterInput}
     * @return a {@link EventFilterInput}
     */
    @jakarta.annotation.Nullable
    public EventFilterInput getEventFilterInput() {
        return this.backingStore.get("eventFilterInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getEventFilterInput() != null) {
            return this.getEventFilterInput().getFieldDeserializers();
        } else if (this.getFilterPropertyLeafInput() != null) {
            return this.getFilterPropertyLeafInput().getFieldDeserializers();
        } else if (this.getSentByLeafInput() != null) {
            return this.getSentByLeafInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the FilterPropertyLeafInput property value. Composed type representation for type {@link FilterPropertyLeafInput}
     * @return a {@link FilterPropertyLeafInput}
     */
    @jakarta.annotation.Nullable
    public FilterPropertyLeafInput getFilterPropertyLeafInput() {
        return this.backingStore.get("filterPropertyLeafInput");
    }
    /**
     * Gets the SentByLeafInput property value. Composed type representation for type {@link SentByLeafInput}
     * @return a {@link SentByLeafInput}
     */
    @jakarta.annotation.Nullable
    public SentByLeafInput getSentByLeafInput() {
        return this.backingStore.get("sentByLeafInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getEventFilterInput() != null) {
            writer.writeObjectValue(null, this.getEventFilterInput());
        } else if (this.getFilterPropertyLeafInput() != null) {
            writer.writeObjectValue(null, this.getFilterPropertyLeafInput());
        } else if (this.getSentByLeafInput() != null) {
            writer.writeObjectValue(null, this.getSentByLeafInput());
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
     * Sets the EventFilterInput property value. Composed type representation for type {@link EventFilterInput}
     * @param value Value to set for the EventFilterInput property.
     */
    public void setEventFilterInput(@jakarta.annotation.Nullable final EventFilterInput value) {
        this.backingStore.set("eventFilterInput", value);
    }
    /**
     * Sets the FilterPropertyLeafInput property value. Composed type representation for type {@link FilterPropertyLeafInput}
     * @param value Value to set for the FilterPropertyLeafInput property.
     */
    public void setFilterPropertyLeafInput(@jakarta.annotation.Nullable final FilterPropertyLeafInput value) {
        this.backingStore.set("filterPropertyLeafInput", value);
    }
    /**
     * Sets the SentByLeafInput property value. Composed type representation for type {@link SentByLeafInput}
     * @param value Value to set for the SentByLeafInput property.
     */
    public void setSentByLeafInput(@jakarta.annotation.Nullable final SentByLeafInput value) {
        this.backingStore.set("sentByLeafInput", value);
    }
}
