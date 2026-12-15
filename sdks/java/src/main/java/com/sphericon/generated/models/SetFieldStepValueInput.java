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
 * Composed type wrapper for classes {@link SetFieldClearInput}, {@link SetFieldLiteralInput}, {@link SetFieldStepPropertyInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SetFieldStepValueInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SetFieldStepValueInput} and sets the default values.
     */
    public SetFieldStepValueInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SetFieldStepValueInput}
     */
    @jakarta.annotation.Nonnull
    public static SetFieldStepValueInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final SetFieldStepValueInput result = new SetFieldStepValueInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("clear".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldClearInput(new SetFieldClearInput());
            } else if ("literal".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldLiteralInput(new SetFieldLiteralInput());
            } else if ("property".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldStepPropertyInput(new SetFieldStepPropertyInput());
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
        if (this.getSetFieldClearInput() != null) {
            return this.getSetFieldClearInput().getFieldDeserializers();
        } else if (this.getSetFieldLiteralInput() != null) {
            return this.getSetFieldLiteralInput().getFieldDeserializers();
        } else if (this.getSetFieldStepPropertyInput() != null) {
            return this.getSetFieldStepPropertyInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the SetFieldClearInput property value. Composed type representation for type {@link SetFieldClearInput}
     * @return a {@link SetFieldClearInput}
     */
    @jakarta.annotation.Nullable
    public SetFieldClearInput getSetFieldClearInput() {
        return this.backingStore.get("setFieldClearInput");
    }
    /**
     * Gets the SetFieldLiteralInput property value. Composed type representation for type {@link SetFieldLiteralInput}
     * @return a {@link SetFieldLiteralInput}
     */
    @jakarta.annotation.Nullable
    public SetFieldLiteralInput getSetFieldLiteralInput() {
        return this.backingStore.get("setFieldLiteralInput");
    }
    /**
     * Gets the SetFieldStepPropertyInput property value. Composed type representation for type {@link SetFieldStepPropertyInput}
     * @return a {@link SetFieldStepPropertyInput}
     */
    @jakarta.annotation.Nullable
    public SetFieldStepPropertyInput getSetFieldStepPropertyInput() {
        return this.backingStore.get("setFieldStepPropertyInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getSetFieldClearInput() != null) {
            writer.writeObjectValue(null, this.getSetFieldClearInput());
        } else if (this.getSetFieldLiteralInput() != null) {
            writer.writeObjectValue(null, this.getSetFieldLiteralInput());
        } else if (this.getSetFieldStepPropertyInput() != null) {
            writer.writeObjectValue(null, this.getSetFieldStepPropertyInput());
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
     * Sets the SetFieldClearInput property value. Composed type representation for type {@link SetFieldClearInput}
     * @param value Value to set for the SetFieldClearInput property.
     */
    public void setSetFieldClearInput(@jakarta.annotation.Nullable final SetFieldClearInput value) {
        this.backingStore.set("setFieldClearInput", value);
    }
    /**
     * Sets the SetFieldLiteralInput property value. Composed type representation for type {@link SetFieldLiteralInput}
     * @param value Value to set for the SetFieldLiteralInput property.
     */
    public void setSetFieldLiteralInput(@jakarta.annotation.Nullable final SetFieldLiteralInput value) {
        this.backingStore.set("setFieldLiteralInput", value);
    }
    /**
     * Sets the SetFieldStepPropertyInput property value. Composed type representation for type {@link SetFieldStepPropertyInput}
     * @param value Value to set for the SetFieldStepPropertyInput property.
     */
    public void setSetFieldStepPropertyInput(@jakarta.annotation.Nullable final SetFieldStepPropertyInput value) {
        this.backingStore.set("setFieldStepPropertyInput", value);
    }
}
