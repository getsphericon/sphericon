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
 * Composed type wrapper for classes {@link SesEventPublishingFormResource}, {@link SesSnsFormResource}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SesFormResource implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SesFormResource} and sets the default values.
     */
    public SesFormResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SesFormResource}
     */
    @jakarta.annotation.Nonnull
    public static SesFormResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final SesFormResource result = new SesFormResource();
        final ParseNode mappingValueNode = parseNode.getChildNode("form");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("eventPublishing".equalsIgnoreCase(mappingValue)) {
                result.setSesEventPublishingFormResource(new SesEventPublishingFormResource());
            } else if ("sns".equalsIgnoreCase(mappingValue)) {
                result.setSesSnsFormResource(new SesSnsFormResource());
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
        if (this.getSesEventPublishingFormResource() != null) {
            return this.getSesEventPublishingFormResource().getFieldDeserializers();
        } else if (this.getSesSnsFormResource() != null) {
            return this.getSesSnsFormResource().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the SesEventPublishingFormResource property value. Composed type representation for type {@link SesEventPublishingFormResource}
     * @return a {@link SesEventPublishingFormResource}
     */
    @jakarta.annotation.Nullable
    public SesEventPublishingFormResource getSesEventPublishingFormResource() {
        return this.backingStore.get("sesEventPublishingFormResource");
    }
    /**
     * Gets the SesSnsFormResource property value. Composed type representation for type {@link SesSnsFormResource}
     * @return a {@link SesSnsFormResource}
     */
    @jakarta.annotation.Nullable
    public SesSnsFormResource getSesSnsFormResource() {
        return this.backingStore.get("sesSnsFormResource");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getSesEventPublishingFormResource() != null) {
            writer.writeObjectValue(null, this.getSesEventPublishingFormResource());
        } else if (this.getSesSnsFormResource() != null) {
            writer.writeObjectValue(null, this.getSesSnsFormResource());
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
     * Sets the SesEventPublishingFormResource property value. Composed type representation for type {@link SesEventPublishingFormResource}
     * @param value Value to set for the SesEventPublishingFormResource property.
     */
    public void setSesEventPublishingFormResource(@jakarta.annotation.Nullable final SesEventPublishingFormResource value) {
        this.backingStore.set("sesEventPublishingFormResource", value);
    }
    /**
     * Sets the SesSnsFormResource property value. Composed type representation for type {@link SesSnsFormResource}
     * @param value Value to set for the SesSnsFormResource property.
     */
    public void setSesSnsFormResource(@jakarta.annotation.Nullable final SesSnsFormResource value) {
        this.backingStore.set("sesSnsFormResource", value);
    }
}
