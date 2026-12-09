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
 * Composed type wrapper for classes {@link BirthdayDateField}, {@link CustomFieldDateField}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class DateField implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link DateField} and sets the default values.
     */
    public DateField() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link DateField}
     */
    @jakarta.annotation.Nonnull
    public static DateField createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final DateField result = new DateField();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("birthday".equalsIgnoreCase(mappingValue)) {
                result.setBirthdayDateField(new BirthdayDateField());
            } else if ("customField".equalsIgnoreCase(mappingValue)) {
                result.setCustomFieldDateField(new CustomFieldDateField());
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
     * Gets the BirthdayDateField property value. Composed type representation for type {@link BirthdayDateField}
     * @return a {@link BirthdayDateField}
     */
    @jakarta.annotation.Nullable
    public BirthdayDateField getBirthdayDateField() {
        return this.backingStore.get("birthdayDateField");
    }
    /**
     * Gets the CustomFieldDateField property value. Composed type representation for type {@link CustomFieldDateField}
     * @return a {@link CustomFieldDateField}
     */
    @jakarta.annotation.Nullable
    public CustomFieldDateField getCustomFieldDateField() {
        return this.backingStore.get("customFieldDateField");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getBirthdayDateField() != null) {
            return this.getBirthdayDateField().getFieldDeserializers();
        } else if (this.getCustomFieldDateField() != null) {
            return this.getCustomFieldDateField().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getBirthdayDateField() != null) {
            writer.writeObjectValue(null, this.getBirthdayDateField());
        } else if (this.getCustomFieldDateField() != null) {
            writer.writeObjectValue(null, this.getCustomFieldDateField());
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
     * Sets the BirthdayDateField property value. Composed type representation for type {@link BirthdayDateField}
     * @param value Value to set for the BirthdayDateField property.
     */
    public void setBirthdayDateField(@jakarta.annotation.Nullable final BirthdayDateField value) {
        this.backingStore.set("birthdayDateField", value);
    }
    /**
     * Sets the CustomFieldDateField property value. Composed type representation for type {@link CustomFieldDateField}
     * @param value Value to set for the CustomFieldDateField property.
     */
    public void setCustomFieldDateField(@jakarta.annotation.Nullable final CustomFieldDateField value) {
        this.backingStore.set("customFieldDateField", value);
    }
}
