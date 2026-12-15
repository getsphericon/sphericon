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
 * Composed type wrapper for classes {@link SetFieldClear}, {@link SetFieldLiteral}, {@link SetFieldProperty}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SetFieldValue implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SetFieldValue} and sets the default values.
     */
    public SetFieldValue() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SetFieldValue}
     */
    @jakarta.annotation.Nonnull
    public static SetFieldValue createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final SetFieldValue result = new SetFieldValue();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("clear".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldClear(new SetFieldClear());
            } else if ("literal".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldLiteral(new SetFieldLiteral());
            } else if ("property".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldProperty(new SetFieldProperty());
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
        } else if (this.getSetFieldProperty() != null) {
            return this.getSetFieldProperty().getFieldDeserializers();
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
     * Gets the SetFieldProperty property value. Composed type representation for type {@link SetFieldProperty}
     * @return a {@link SetFieldProperty}
     */
    @jakarta.annotation.Nullable
    public SetFieldProperty getSetFieldProperty() {
        return this.backingStore.get("setFieldProperty");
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
        } else if (this.getSetFieldProperty() != null) {
            writer.writeObjectValue(null, this.getSetFieldProperty());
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
     * Sets the SetFieldProperty property value. Composed type representation for type {@link SetFieldProperty}
     * @param value Value to set for the SetFieldProperty property.
     */
    public void setSetFieldProperty(@jakarta.annotation.Nullable final SetFieldProperty value) {
        this.backingStore.set("setFieldProperty", value);
    }
}
