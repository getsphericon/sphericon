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
 * Composed type wrapper for classes {@link CreateSesEventPublishingFormInput}, {@link SesSnsFormInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateSesFormInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateSesFormInput} and sets the default values.
     */
    public CreateSesFormInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateSesFormInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateSesFormInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final CreateSesFormInput result = new CreateSesFormInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("form");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("eventPublishing".equalsIgnoreCase(mappingValue)) {
                result.setCreateSesEventPublishingFormInput(new CreateSesEventPublishingFormInput());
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
     * Gets the CreateSesEventPublishingFormInput property value. Composed type representation for type {@link CreateSesEventPublishingFormInput}
     * @return a {@link CreateSesEventPublishingFormInput}
     */
    @jakarta.annotation.Nullable
    public CreateSesEventPublishingFormInput getCreateSesEventPublishingFormInput() {
        return this.backingStore.get("createSesEventPublishingFormInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getCreateSesEventPublishingFormInput() != null) {
            return this.getCreateSesEventPublishingFormInput().getFieldDeserializers();
        } else if (this.getSesSnsFormInput() != null) {
            return this.getSesSnsFormInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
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
        if (this.getCreateSesEventPublishingFormInput() != null) {
            writer.writeObjectValue(null, this.getCreateSesEventPublishingFormInput());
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
     * Sets the CreateSesEventPublishingFormInput property value. Composed type representation for type {@link CreateSesEventPublishingFormInput}
     * @param value Value to set for the CreateSesEventPublishingFormInput property.
     */
    public void setCreateSesEventPublishingFormInput(@jakarta.annotation.Nullable final CreateSesEventPublishingFormInput value) {
        this.backingStore.set("createSesEventPublishingFormInput", value);
    }
    /**
     * Sets the SesSnsFormInput property value. Composed type representation for type {@link SesSnsFormInput}
     * @param value Value to set for the SesSnsFormInput property.
     */
    public void setSesSnsFormInput(@jakarta.annotation.Nullable final SesSnsFormInput value) {
        this.backingStore.set("sesSnsFormInput", value);
    }
}
