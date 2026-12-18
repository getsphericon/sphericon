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
 * Composed type wrapper for classes {@link CustomerEventSelection}, {@link InstanceActivityWebhookSelection}, {@link OperationalWebhookSelection}, {@link SystemEventSelection}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WebhookEventSelection implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WebhookEventSelection} and sets the default values.
     */
    public WebhookEventSelection() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WebhookEventSelection}
     */
    @jakarta.annotation.Nonnull
    public static WebhookEventSelection createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final WebhookEventSelection result = new WebhookEventSelection();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("customer".equalsIgnoreCase(mappingValue)) {
                result.setCustomerEventSelection(new CustomerEventSelection());
            } else if ("instanceActivity".equalsIgnoreCase(mappingValue)) {
                result.setInstanceActivityWebhookSelection(new InstanceActivityWebhookSelection());
            } else if ("operational".equalsIgnoreCase(mappingValue)) {
                result.setOperationalWebhookSelection(new OperationalWebhookSelection());
            } else if ("system".equalsIgnoreCase(mappingValue)) {
                result.setSystemEventSelection(new SystemEventSelection());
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
     * Gets the CustomerEventSelection property value. Composed type representation for type {@link CustomerEventSelection}
     * @return a {@link CustomerEventSelection}
     */
    @jakarta.annotation.Nullable
    public CustomerEventSelection getCustomerEventSelection() {
        return this.backingStore.get("customerEventSelection");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getCustomerEventSelection() != null) {
            return this.getCustomerEventSelection().getFieldDeserializers();
        } else if (this.getInstanceActivityWebhookSelection() != null) {
            return this.getInstanceActivityWebhookSelection().getFieldDeserializers();
        } else if (this.getOperationalWebhookSelection() != null) {
            return this.getOperationalWebhookSelection().getFieldDeserializers();
        } else if (this.getSystemEventSelection() != null) {
            return this.getSystemEventSelection().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the InstanceActivityWebhookSelection property value. Composed type representation for type {@link InstanceActivityWebhookSelection}
     * @return a {@link InstanceActivityWebhookSelection}
     */
    @jakarta.annotation.Nullable
    public InstanceActivityWebhookSelection getInstanceActivityWebhookSelection() {
        return this.backingStore.get("instanceActivityWebhookSelection");
    }
    /**
     * Gets the OperationalWebhookSelection property value. Composed type representation for type {@link OperationalWebhookSelection}
     * @return a {@link OperationalWebhookSelection}
     */
    @jakarta.annotation.Nullable
    public OperationalWebhookSelection getOperationalWebhookSelection() {
        return this.backingStore.get("operationalWebhookSelection");
    }
    /**
     * Gets the SystemEventSelection property value. Composed type representation for type {@link SystemEventSelection}
     * @return a {@link SystemEventSelection}
     */
    @jakarta.annotation.Nullable
    public SystemEventSelection getSystemEventSelection() {
        return this.backingStore.get("systemEventSelection");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getCustomerEventSelection() != null) {
            writer.writeObjectValue(null, this.getCustomerEventSelection());
        } else if (this.getInstanceActivityWebhookSelection() != null) {
            writer.writeObjectValue(null, this.getInstanceActivityWebhookSelection());
        } else if (this.getOperationalWebhookSelection() != null) {
            writer.writeObjectValue(null, this.getOperationalWebhookSelection());
        } else if (this.getSystemEventSelection() != null) {
            writer.writeObjectValue(null, this.getSystemEventSelection());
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
     * Sets the CustomerEventSelection property value. Composed type representation for type {@link CustomerEventSelection}
     * @param value Value to set for the CustomerEventSelection property.
     */
    public void setCustomerEventSelection(@jakarta.annotation.Nullable final CustomerEventSelection value) {
        this.backingStore.set("customerEventSelection", value);
    }
    /**
     * Sets the InstanceActivityWebhookSelection property value. Composed type representation for type {@link InstanceActivityWebhookSelection}
     * @param value Value to set for the InstanceActivityWebhookSelection property.
     */
    public void setInstanceActivityWebhookSelection(@jakarta.annotation.Nullable final InstanceActivityWebhookSelection value) {
        this.backingStore.set("instanceActivityWebhookSelection", value);
    }
    /**
     * Sets the OperationalWebhookSelection property value. Composed type representation for type {@link OperationalWebhookSelection}
     * @param value Value to set for the OperationalWebhookSelection property.
     */
    public void setOperationalWebhookSelection(@jakarta.annotation.Nullable final OperationalWebhookSelection value) {
        this.backingStore.set("operationalWebhookSelection", value);
    }
    /**
     * Sets the SystemEventSelection property value. Composed type representation for type {@link SystemEventSelection}
     * @param value Value to set for the SystemEventSelection property.
     */
    public void setSystemEventSelection(@jakarta.annotation.Nullable final SystemEventSelection value) {
        this.backingStore.set("systemEventSelection", value);
    }
}
