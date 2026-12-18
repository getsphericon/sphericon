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
 * Composed type wrapper for classes {@link CountCustomerEventSelectionInput}, {@link CountSystemEventSelectionInput}, {@link InstanceActivityEventSelectionInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventCountSelectionInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventCountSelectionInput} and sets the default values.
     */
    public EventCountSelectionInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventCountSelectionInput}
     */
    @jakarta.annotation.Nonnull
    public static EventCountSelectionInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final EventCountSelectionInput result = new EventCountSelectionInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("customer".equalsIgnoreCase(mappingValue)) {
                result.setCountCustomerEventSelectionInput(new CountCustomerEventSelectionInput());
            } else if ("system".equalsIgnoreCase(mappingValue)) {
                result.setCountSystemEventSelectionInput(new CountSystemEventSelectionInput());
            } else if ("instanceActivity".equalsIgnoreCase(mappingValue)) {
                result.setInstanceActivityEventSelectionInput(new InstanceActivityEventSelectionInput());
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
     * Gets the CountCustomerEventSelectionInput property value. Composed type representation for type {@link CountCustomerEventSelectionInput}
     * @return a {@link CountCustomerEventSelectionInput}
     */
    @jakarta.annotation.Nullable
    public CountCustomerEventSelectionInput getCountCustomerEventSelectionInput() {
        return this.backingStore.get("countCustomerEventSelectionInput");
    }
    /**
     * Gets the CountSystemEventSelectionInput property value. Composed type representation for type {@link CountSystemEventSelectionInput}
     * @return a {@link CountSystemEventSelectionInput}
     */
    @jakarta.annotation.Nullable
    public CountSystemEventSelectionInput getCountSystemEventSelectionInput() {
        return this.backingStore.get("countSystemEventSelectionInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getCountCustomerEventSelectionInput() != null) {
            return this.getCountCustomerEventSelectionInput().getFieldDeserializers();
        } else if (this.getCountSystemEventSelectionInput() != null) {
            return this.getCountSystemEventSelectionInput().getFieldDeserializers();
        } else if (this.getInstanceActivityEventSelectionInput() != null) {
            return this.getInstanceActivityEventSelectionInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the InstanceActivityEventSelectionInput property value. Composed type representation for type {@link InstanceActivityEventSelectionInput}
     * @return a {@link InstanceActivityEventSelectionInput}
     */
    @jakarta.annotation.Nullable
    public InstanceActivityEventSelectionInput getInstanceActivityEventSelectionInput() {
        return this.backingStore.get("instanceActivityEventSelectionInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getCountCustomerEventSelectionInput() != null) {
            writer.writeObjectValue(null, this.getCountCustomerEventSelectionInput());
        } else if (this.getCountSystemEventSelectionInput() != null) {
            writer.writeObjectValue(null, this.getCountSystemEventSelectionInput());
        } else if (this.getInstanceActivityEventSelectionInput() != null) {
            writer.writeObjectValue(null, this.getInstanceActivityEventSelectionInput());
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
     * Sets the CountCustomerEventSelectionInput property value. Composed type representation for type {@link CountCustomerEventSelectionInput}
     * @param value Value to set for the CountCustomerEventSelectionInput property.
     */
    public void setCountCustomerEventSelectionInput(@jakarta.annotation.Nullable final CountCustomerEventSelectionInput value) {
        this.backingStore.set("countCustomerEventSelectionInput", value);
    }
    /**
     * Sets the CountSystemEventSelectionInput property value. Composed type representation for type {@link CountSystemEventSelectionInput}
     * @param value Value to set for the CountSystemEventSelectionInput property.
     */
    public void setCountSystemEventSelectionInput(@jakarta.annotation.Nullable final CountSystemEventSelectionInput value) {
        this.backingStore.set("countSystemEventSelectionInput", value);
    }
    /**
     * Sets the InstanceActivityEventSelectionInput property value. Composed type representation for type {@link InstanceActivityEventSelectionInput}
     * @param value Value to set for the InstanceActivityEventSelectionInput property.
     */
    public void setInstanceActivityEventSelectionInput(@jakarta.annotation.Nullable final InstanceActivityEventSelectionInput value) {
        this.backingStore.set("instanceActivityEventSelectionInput", value);
    }
}
