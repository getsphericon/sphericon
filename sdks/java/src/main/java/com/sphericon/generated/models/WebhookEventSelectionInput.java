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
 * Composed type wrapper for classes {@link CustomerWebhookSelectionInput}, {@link InstanceActivityWebhookSelectionInput}, {@link OperationalWebhookSelectionInput}, {@link SystemWebhookSelectionInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WebhookEventSelectionInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WebhookEventSelectionInput} and sets the default values.
     */
    public WebhookEventSelectionInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WebhookEventSelectionInput}
     */
    @jakarta.annotation.Nonnull
    public static WebhookEventSelectionInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final WebhookEventSelectionInput result = new WebhookEventSelectionInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("customer".equalsIgnoreCase(mappingValue)) {
                result.setCustomerWebhookSelectionInput(new CustomerWebhookSelectionInput());
            } else if ("instanceActivity".equalsIgnoreCase(mappingValue)) {
                result.setInstanceActivityWebhookSelectionInput(new InstanceActivityWebhookSelectionInput());
            } else if ("operational".equalsIgnoreCase(mappingValue)) {
                result.setOperationalWebhookSelectionInput(new OperationalWebhookSelectionInput());
            } else if ("system".equalsIgnoreCase(mappingValue)) {
                result.setSystemWebhookSelectionInput(new SystemWebhookSelectionInput());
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
     * Gets the CustomerWebhookSelectionInput property value. Composed type representation for type {@link CustomerWebhookSelectionInput}
     * @return a {@link CustomerWebhookSelectionInput}
     */
    @jakarta.annotation.Nullable
    public CustomerWebhookSelectionInput getCustomerWebhookSelectionInput() {
        return this.backingStore.get("customerWebhookSelectionInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getCustomerWebhookSelectionInput() != null) {
            return this.getCustomerWebhookSelectionInput().getFieldDeserializers();
        } else if (this.getInstanceActivityWebhookSelectionInput() != null) {
            return this.getInstanceActivityWebhookSelectionInput().getFieldDeserializers();
        } else if (this.getOperationalWebhookSelectionInput() != null) {
            return this.getOperationalWebhookSelectionInput().getFieldDeserializers();
        } else if (this.getSystemWebhookSelectionInput() != null) {
            return this.getSystemWebhookSelectionInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the InstanceActivityWebhookSelectionInput property value. Composed type representation for type {@link InstanceActivityWebhookSelectionInput}
     * @return a {@link InstanceActivityWebhookSelectionInput}
     */
    @jakarta.annotation.Nullable
    public InstanceActivityWebhookSelectionInput getInstanceActivityWebhookSelectionInput() {
        return this.backingStore.get("instanceActivityWebhookSelectionInput");
    }
    /**
     * Gets the OperationalWebhookSelectionInput property value. Composed type representation for type {@link OperationalWebhookSelectionInput}
     * @return a {@link OperationalWebhookSelectionInput}
     */
    @jakarta.annotation.Nullable
    public OperationalWebhookSelectionInput getOperationalWebhookSelectionInput() {
        return this.backingStore.get("operationalWebhookSelectionInput");
    }
    /**
     * Gets the SystemWebhookSelectionInput property value. Composed type representation for type {@link SystemWebhookSelectionInput}
     * @return a {@link SystemWebhookSelectionInput}
     */
    @jakarta.annotation.Nullable
    public SystemWebhookSelectionInput getSystemWebhookSelectionInput() {
        return this.backingStore.get("systemWebhookSelectionInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getCustomerWebhookSelectionInput() != null) {
            writer.writeObjectValue(null, this.getCustomerWebhookSelectionInput());
        } else if (this.getInstanceActivityWebhookSelectionInput() != null) {
            writer.writeObjectValue(null, this.getInstanceActivityWebhookSelectionInput());
        } else if (this.getOperationalWebhookSelectionInput() != null) {
            writer.writeObjectValue(null, this.getOperationalWebhookSelectionInput());
        } else if (this.getSystemWebhookSelectionInput() != null) {
            writer.writeObjectValue(null, this.getSystemWebhookSelectionInput());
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
     * Sets the CustomerWebhookSelectionInput property value. Composed type representation for type {@link CustomerWebhookSelectionInput}
     * @param value Value to set for the CustomerWebhookSelectionInput property.
     */
    public void setCustomerWebhookSelectionInput(@jakarta.annotation.Nullable final CustomerWebhookSelectionInput value) {
        this.backingStore.set("customerWebhookSelectionInput", value);
    }
    /**
     * Sets the InstanceActivityWebhookSelectionInput property value. Composed type representation for type {@link InstanceActivityWebhookSelectionInput}
     * @param value Value to set for the InstanceActivityWebhookSelectionInput property.
     */
    public void setInstanceActivityWebhookSelectionInput(@jakarta.annotation.Nullable final InstanceActivityWebhookSelectionInput value) {
        this.backingStore.set("instanceActivityWebhookSelectionInput", value);
    }
    /**
     * Sets the OperationalWebhookSelectionInput property value. Composed type representation for type {@link OperationalWebhookSelectionInput}
     * @param value Value to set for the OperationalWebhookSelectionInput property.
     */
    public void setOperationalWebhookSelectionInput(@jakarta.annotation.Nullable final OperationalWebhookSelectionInput value) {
        this.backingStore.set("operationalWebhookSelectionInput", value);
    }
    /**
     * Sets the SystemWebhookSelectionInput property value. Composed type representation for type {@link SystemWebhookSelectionInput}
     * @param value Value to set for the SystemWebhookSelectionInput property.
     */
    public void setSystemWebhookSelectionInput(@jakarta.annotation.Nullable final SystemWebhookSelectionInput value) {
        this.backingStore.set("systemWebhookSelectionInput", value);
    }
}
