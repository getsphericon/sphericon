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
 * Composed type wrapper for classes {@link ElementFilterInput}, {@link ElementPropertyLeafInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ElementFilterNodeInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ElementFilterNodeInput} and sets the default values.
     */
    public ElementFilterNodeInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ElementFilterNodeInput}
     */
    @jakarta.annotation.Nonnull
    public static ElementFilterNodeInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final ElementFilterNodeInput result = new ElementFilterNodeInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("group".equalsIgnoreCase(mappingValue)) {
                result.setElementFilterInput(new ElementFilterInput());
            } else if ("property".equalsIgnoreCase(mappingValue)) {
                result.setElementPropertyLeafInput(new ElementPropertyLeafInput());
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
     * Gets the ElementFilterInput property value. Composed type representation for type {@link ElementFilterInput}
     * @return a {@link ElementFilterInput}
     */
    @jakarta.annotation.Nullable
    public ElementFilterInput getElementFilterInput() {
        return this.backingStore.get("elementFilterInput");
    }
    /**
     * Gets the ElementPropertyLeafInput property value. Composed type representation for type {@link ElementPropertyLeafInput}
     * @return a {@link ElementPropertyLeafInput}
     */
    @jakarta.annotation.Nullable
    public ElementPropertyLeafInput getElementPropertyLeafInput() {
        return this.backingStore.get("elementPropertyLeafInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getElementFilterInput() != null) {
            return this.getElementFilterInput().getFieldDeserializers();
        } else if (this.getElementPropertyLeafInput() != null) {
            return this.getElementPropertyLeafInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getElementFilterInput() != null) {
            writer.writeObjectValue(null, this.getElementFilterInput());
        } else if (this.getElementPropertyLeafInput() != null) {
            writer.writeObjectValue(null, this.getElementPropertyLeafInput());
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
     * Sets the ElementFilterInput property value. Composed type representation for type {@link ElementFilterInput}
     * @param value Value to set for the ElementFilterInput property.
     */
    public void setElementFilterInput(@jakarta.annotation.Nullable final ElementFilterInput value) {
        this.backingStore.set("elementFilterInput", value);
    }
    /**
     * Sets the ElementPropertyLeafInput property value. Composed type representation for type {@link ElementPropertyLeafInput}
     * @param value Value to set for the ElementPropertyLeafInput property.
     */
    public void setElementPropertyLeafInput(@jakarta.annotation.Nullable final ElementPropertyLeafInput value) {
        this.backingStore.set("elementPropertyLeafInput", value);
    }
}
