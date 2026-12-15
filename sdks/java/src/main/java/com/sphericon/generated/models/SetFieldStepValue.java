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
 * Composed type wrapper for classes {@link SetFieldClear}, {@link SetFieldLiteral}, {@link SetFieldStepProperty}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SetFieldStepValue implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SetFieldStepValue} and sets the default values.
     */
    public SetFieldStepValue() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SetFieldStepValue}
     */
    @jakarta.annotation.Nonnull
    public static SetFieldStepValue createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final SetFieldStepValue result = new SetFieldStepValue();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("clear".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldClear(new SetFieldClear());
            } else if ("literal".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldLiteral(new SetFieldLiteral());
            } else if ("property".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldStepProperty(new SetFieldStepProperty());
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
        if (this.getSetFieldClear() != null) {
            return this.getSetFieldClear().getFieldDeserializers();
        } else if (this.getSetFieldLiteral() != null) {
            return this.getSetFieldLiteral().getFieldDeserializers();
        } else if (this.getSetFieldStepProperty() != null) {
            return this.getSetFieldStepProperty().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the SetFieldClear property value. Composed type representation for type {@link SetFieldClear}
     * @return a {@link SetFieldClear}
     */
    @jakarta.annotation.Nullable
    public SetFieldClear getSetFieldClear() {
        return this.backingStore.get("setFieldClear");
    }
    /**
     * Gets the SetFieldLiteral property value. Composed type representation for type {@link SetFieldLiteral}
     * @return a {@link SetFieldLiteral}
     */
    @jakarta.annotation.Nullable
    public SetFieldLiteral getSetFieldLiteral() {
        return this.backingStore.get("setFieldLiteral");
    }
    /**
     * Gets the SetFieldStepProperty property value. Composed type representation for type {@link SetFieldStepProperty}
     * @return a {@link SetFieldStepProperty}
     */
    @jakarta.annotation.Nullable
    public SetFieldStepProperty getSetFieldStepProperty() {
        return this.backingStore.get("setFieldStepProperty");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getSetFieldClear() != null) {
            writer.writeObjectValue(null, this.getSetFieldClear());
        } else if (this.getSetFieldLiteral() != null) {
            writer.writeObjectValue(null, this.getSetFieldLiteral());
        } else if (this.getSetFieldStepProperty() != null) {
            writer.writeObjectValue(null, this.getSetFieldStepProperty());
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
     * Sets the SetFieldClear property value. Composed type representation for type {@link SetFieldClear}
     * @param value Value to set for the SetFieldClear property.
     */
    public void setSetFieldClear(@jakarta.annotation.Nullable final SetFieldClear value) {
        this.backingStore.set("setFieldClear", value);
    }
    /**
     * Sets the SetFieldLiteral property value. Composed type representation for type {@link SetFieldLiteral}
     * @param value Value to set for the SetFieldLiteral property.
     */
    public void setSetFieldLiteral(@jakarta.annotation.Nullable final SetFieldLiteral value) {
        this.backingStore.set("setFieldLiteral", value);
    }
    /**
     * Sets the SetFieldStepProperty property value. Composed type representation for type {@link SetFieldStepProperty}
     * @param value Value to set for the SetFieldStepProperty property.
     */
    public void setSetFieldStepProperty(@jakarta.annotation.Nullable final SetFieldStepProperty value) {
        this.backingStore.set("setFieldStepProperty", value);
    }
}
