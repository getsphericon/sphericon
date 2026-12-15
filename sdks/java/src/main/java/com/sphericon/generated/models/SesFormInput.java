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
 * Composed type wrapper for classes {@link SesEventPublishingFormInput}, {@link SesSnsFormInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SesFormInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SesFormInput} and sets the default values.
     */
    public SesFormInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SesFormInput}
     */
    @jakarta.annotation.Nonnull
    public static SesFormInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final SesFormInput result = new SesFormInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("form");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("eventPublishing".equalsIgnoreCase(mappingValue)) {
                result.setSesEventPublishingFormInput(new SesEventPublishingFormInput());
            } else if ("sns".equalsIgnoreCase(mappingValue)) {
                result.setSesSnsFormInput(new SesSnsFormInput());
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
        if (this.getSesEventPublishingFormInput() != null) {
            return this.getSesEventPublishingFormInput().getFieldDeserializers();
        } else if (this.getSesSnsFormInput() != null) {
            return this.getSesSnsFormInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the SesEventPublishingFormInput property value. Composed type representation for type {@link SesEventPublishingFormInput}
     * @return a {@link SesEventPublishingFormInput}
     */
    @jakarta.annotation.Nullable
    public SesEventPublishingFormInput getSesEventPublishingFormInput() {
        return this.backingStore.get("sesEventPublishingFormInput");
    }
    /**
     * Gets the SesSnsFormInput property value. Composed type representation for type {@link SesSnsFormInput}
     * @return a {@link SesSnsFormInput}
     */
    @jakarta.annotation.Nullable
    public SesSnsFormInput getSesSnsFormInput() {
        return this.backingStore.get("sesSnsFormInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getSesEventPublishingFormInput() != null) {
            writer.writeObjectValue(null, this.getSesEventPublishingFormInput());
        } else if (this.getSesSnsFormInput() != null) {
            writer.writeObjectValue(null, this.getSesSnsFormInput());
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
     * Sets the SesEventPublishingFormInput property value. Composed type representation for type {@link SesEventPublishingFormInput}
     * @param value Value to set for the SesEventPublishingFormInput property.
     */
    public void setSesEventPublishingFormInput(@jakarta.annotation.Nullable final SesEventPublishingFormInput value) {
        this.backingStore.set("sesEventPublishingFormInput", value);
    }
    /**
     * Sets the SesSnsFormInput property value. Composed type representation for type {@link SesSnsFormInput}
     * @param value Value to set for the SesSnsFormInput property.
     */
    public void setSesSnsFormInput(@jakarta.annotation.Nullable final SesSnsFormInput value) {
        this.backingStore.set("sesSnsFormInput", value);
    }
}
