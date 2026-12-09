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
 * Composed type wrapper for classes {@link BirthdayDateFieldInput}, {@link CustomFieldDateFieldInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class DateFieldInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link DateFieldInput} and sets the default values.
     */
    public DateFieldInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link DateFieldInput}
     */
    @jakarta.annotation.Nonnull
    public static DateFieldInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final DateFieldInput result = new DateFieldInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("birthday".equalsIgnoreCase(mappingValue)) {
                result.setBirthdayDateFieldInput(new BirthdayDateFieldInput());
            } else if ("customField".equalsIgnoreCase(mappingValue)) {
                result.setCustomFieldDateFieldInput(new CustomFieldDateFieldInput());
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
     * Gets the BirthdayDateFieldInput property value. Composed type representation for type {@link BirthdayDateFieldInput}
     * @return a {@link BirthdayDateFieldInput}
     */
    @jakarta.annotation.Nullable
    public BirthdayDateFieldInput getBirthdayDateFieldInput() {
        return this.backingStore.get("birthdayDateFieldInput");
    }
    /**
     * Gets the CustomFieldDateFieldInput property value. Composed type representation for type {@link CustomFieldDateFieldInput}
     * @return a {@link CustomFieldDateFieldInput}
     */
    @jakarta.annotation.Nullable
    public CustomFieldDateFieldInput getCustomFieldDateFieldInput() {
        return this.backingStore.get("customFieldDateFieldInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getBirthdayDateFieldInput() != null) {
            return this.getBirthdayDateFieldInput().getFieldDeserializers();
        } else if (this.getCustomFieldDateFieldInput() != null) {
            return this.getCustomFieldDateFieldInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getBirthdayDateFieldInput() != null) {
            writer.writeObjectValue(null, this.getBirthdayDateFieldInput());
        } else if (this.getCustomFieldDateFieldInput() != null) {
            writer.writeObjectValue(null, this.getCustomFieldDateFieldInput());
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
     * Sets the BirthdayDateFieldInput property value. Composed type representation for type {@link BirthdayDateFieldInput}
     * @param value Value to set for the BirthdayDateFieldInput property.
     */
    public void setBirthdayDateFieldInput(@jakarta.annotation.Nullable final BirthdayDateFieldInput value) {
        this.backingStore.set("birthdayDateFieldInput", value);
    }
    /**
     * Sets the CustomFieldDateFieldInput property value. Composed type representation for type {@link CustomFieldDateFieldInput}
     * @param value Value to set for the CustomFieldDateFieldInput property.
     */
    public void setCustomFieldDateFieldInput(@jakarta.annotation.Nullable final CustomFieldDateFieldInput value) {
        this.backingStore.set("customFieldDateFieldInput", value);
    }
}
