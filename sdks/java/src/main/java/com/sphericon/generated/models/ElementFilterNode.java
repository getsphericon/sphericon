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
 * Composed type wrapper for classes {@link ElementFilter}, {@link ElementPropertyLeaf}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ElementFilterNode implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ElementFilterNode} and sets the default values.
     */
    public ElementFilterNode() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ElementFilterNode}
     */
    @jakarta.annotation.Nonnull
    public static ElementFilterNode createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final ElementFilterNode result = new ElementFilterNode();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("group".equalsIgnoreCase(mappingValue)) {
                result.setElementFilter(new ElementFilter());
            } else if ("property".equalsIgnoreCase(mappingValue)) {
                result.setElementPropertyLeaf(new ElementPropertyLeaf());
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
     * Gets the ElementFilter property value. Composed type representation for type {@link ElementFilter}
     * @return a {@link ElementFilter}
     */
    @jakarta.annotation.Nullable
    public ElementFilter getElementFilter() {
        return this.backingStore.get("elementFilter");
    }
    /**
     * Gets the ElementPropertyLeaf property value. Composed type representation for type {@link ElementPropertyLeaf}
     * @return a {@link ElementPropertyLeaf}
     */
    @jakarta.annotation.Nullable
    public ElementPropertyLeaf getElementPropertyLeaf() {
        return this.backingStore.get("elementPropertyLeaf");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getElementFilter() != null) {
            return this.getElementFilter().getFieldDeserializers();
        } else if (this.getElementPropertyLeaf() != null) {
            return this.getElementPropertyLeaf().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getElementFilter() != null) {
            writer.writeObjectValue(null, this.getElementFilter());
        } else if (this.getElementPropertyLeaf() != null) {
            writer.writeObjectValue(null, this.getElementPropertyLeaf());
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
     * Sets the ElementFilter property value. Composed type representation for type {@link ElementFilter}
     * @param value Value to set for the ElementFilter property.
     */
    public void setElementFilter(@jakarta.annotation.Nullable final ElementFilter value) {
        this.backingStore.set("elementFilter", value);
    }
    /**
     * Sets the ElementPropertyLeaf property value. Composed type representation for type {@link ElementPropertyLeaf}
     * @param value Value to set for the ElementPropertyLeaf property.
     */
    public void setElementPropertyLeaf(@jakarta.annotation.Nullable final ElementPropertyLeaf value) {
        this.backingStore.set("elementPropertyLeaf", value);
    }
}
