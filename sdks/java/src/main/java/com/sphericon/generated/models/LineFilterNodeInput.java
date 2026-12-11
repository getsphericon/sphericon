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
 * Composed type wrapper for classes {@link FilterPropertyLeafInput}, {@link LineFilterInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class LineFilterNodeInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link LineFilterNodeInput} and sets the default values.
     */
    public LineFilterNodeInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link LineFilterNodeInput}
     */
    @jakarta.annotation.Nonnull
    public static LineFilterNodeInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final LineFilterNodeInput result = new LineFilterNodeInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("property".equalsIgnoreCase(mappingValue)) {
                result.setFilterPropertyLeafInput(new FilterPropertyLeafInput());
            } else if ("group".equalsIgnoreCase(mappingValue)) {
                result.setLineFilterInput(new LineFilterInput());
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
        if (this.getFilterPropertyLeafInput() != null) {
            return this.getFilterPropertyLeafInput().getFieldDeserializers();
        } else if (this.getLineFilterInput() != null) {
            return this.getLineFilterInput().getFieldDeserializers();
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
     * Gets the LineFilterInput property value. Composed type representation for type {@link LineFilterInput}
     * @return a {@link LineFilterInput}
     */
    @jakarta.annotation.Nullable
    public LineFilterInput getLineFilterInput() {
        return this.backingStore.get("lineFilterInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getFilterPropertyLeafInput() != null) {
            writer.writeObjectValue(null, this.getFilterPropertyLeafInput());
        } else if (this.getLineFilterInput() != null) {
            writer.writeObjectValue(null, this.getLineFilterInput());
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
     * Sets the FilterPropertyLeafInput property value. Composed type representation for type {@link FilterPropertyLeafInput}
     * @param value Value to set for the FilterPropertyLeafInput property.
     */
    public void setFilterPropertyLeafInput(@jakarta.annotation.Nullable final FilterPropertyLeafInput value) {
        this.backingStore.set("filterPropertyLeafInput", value);
    }
    /**
     * Sets the LineFilterInput property value. Composed type representation for type {@link LineFilterInput}
     * @param value Value to set for the LineFilterInput property.
     */
    public void setLineFilterInput(@jakarta.annotation.Nullable final LineFilterInput value) {
        this.backingStore.set("lineFilterInput", value);
    }
}
