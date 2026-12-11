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
 * Composed type wrapper for classes {@link FilterPropertyLeaf}, {@link LineFilter}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class LineFilterNode implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link LineFilterNode} and sets the default values.
     */
    public LineFilterNode() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link LineFilterNode}
     */
    @jakarta.annotation.Nonnull
    public static LineFilterNode createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final LineFilterNode result = new LineFilterNode();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("property".equalsIgnoreCase(mappingValue)) {
                result.setFilterPropertyLeaf(new FilterPropertyLeaf());
            } else if ("group".equalsIgnoreCase(mappingValue)) {
                result.setLineFilter(new LineFilter());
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getFilterPropertyLeaf() != null) {
            return this.getFilterPropertyLeaf().getFieldDeserializers();
        } else if (this.getLineFilter() != null) {
            return this.getLineFilter().getFieldDeserializers();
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
     * Gets the LineFilter property value. Composed type representation for type {@link LineFilter}
     * @return a {@link LineFilter}
     */
    @jakarta.annotation.Nullable
    public LineFilter getLineFilter() {
        return this.backingStore.get("lineFilter");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getFilterPropertyLeaf() != null) {
            writer.writeObjectValue(null, this.getFilterPropertyLeaf());
        } else if (this.getLineFilter() != null) {
            writer.writeObjectValue(null, this.getLineFilter());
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
     * Sets the FilterPropertyLeaf property value. Composed type representation for type {@link FilterPropertyLeaf}
     * @param value Value to set for the FilterPropertyLeaf property.
     */
    public void setFilterPropertyLeaf(@jakarta.annotation.Nullable final FilterPropertyLeaf value) {
        this.backingStore.set("filterPropertyLeaf", value);
    }
    /**
     * Sets the LineFilter property value. Composed type representation for type {@link LineFilter}
     * @param value Value to set for the LineFilter property.
     */
    public void setLineFilter(@jakarta.annotation.Nullable final LineFilter value) {
        this.backingStore.set("lineFilter", value);
    }
}
