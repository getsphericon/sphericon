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
 * Composed type wrapper for classes {@link OnceEnrollmentOccurrence}, {@link YearlyEnrollmentOccurrence}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EnrollmentOccurrence implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EnrollmentOccurrence} and sets the default values.
     */
    public EnrollmentOccurrence() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EnrollmentOccurrence}
     */
    @jakarta.annotation.Nonnull
    public static EnrollmentOccurrence createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final EnrollmentOccurrence result = new EnrollmentOccurrence();
        final ParseNode mappingValueNode = parseNode.getChildNode("recurrence");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("once".equalsIgnoreCase(mappingValue)) {
                result.setOnceEnrollmentOccurrence(new OnceEnrollmentOccurrence());
            } else if ("yearly".equalsIgnoreCase(mappingValue)) {
                result.setYearlyEnrollmentOccurrence(new YearlyEnrollmentOccurrence());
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
        if (this.getOnceEnrollmentOccurrence() != null) {
            return this.getOnceEnrollmentOccurrence().getFieldDeserializers();
        } else if (this.getYearlyEnrollmentOccurrence() != null) {
            return this.getYearlyEnrollmentOccurrence().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the OnceEnrollmentOccurrence property value. Composed type representation for type {@link OnceEnrollmentOccurrence}
     * @return a {@link OnceEnrollmentOccurrence}
     */
    @jakarta.annotation.Nullable
    public OnceEnrollmentOccurrence getOnceEnrollmentOccurrence() {
        return this.backingStore.get("onceEnrollmentOccurrence");
    }
    /**
     * Gets the YearlyEnrollmentOccurrence property value. Composed type representation for type {@link YearlyEnrollmentOccurrence}
     * @return a {@link YearlyEnrollmentOccurrence}
     */
    @jakarta.annotation.Nullable
    public YearlyEnrollmentOccurrence getYearlyEnrollmentOccurrence() {
        return this.backingStore.get("yearlyEnrollmentOccurrence");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getOnceEnrollmentOccurrence() != null) {
            writer.writeObjectValue(null, this.getOnceEnrollmentOccurrence());
        } else if (this.getYearlyEnrollmentOccurrence() != null) {
            writer.writeObjectValue(null, this.getYearlyEnrollmentOccurrence());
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
     * Sets the OnceEnrollmentOccurrence property value. Composed type representation for type {@link OnceEnrollmentOccurrence}
     * @param value Value to set for the OnceEnrollmentOccurrence property.
     */
    public void setOnceEnrollmentOccurrence(@jakarta.annotation.Nullable final OnceEnrollmentOccurrence value) {
        this.backingStore.set("onceEnrollmentOccurrence", value);
    }
    /**
     * Sets the YearlyEnrollmentOccurrence property value. Composed type representation for type {@link YearlyEnrollmentOccurrence}
     * @param value Value to set for the YearlyEnrollmentOccurrence property.
     */
    public void setYearlyEnrollmentOccurrence(@jakarta.annotation.Nullable final YearlyEnrollmentOccurrence value) {
        this.backingStore.set("yearlyEnrollmentOccurrence", value);
    }
}
