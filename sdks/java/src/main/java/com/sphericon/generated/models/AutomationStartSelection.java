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
 * Composed type wrapper for classes {@link AutomationStartSystemSelection}, {@link CustomerEventSelection}, {@link InstanceActivityEventSelection}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationStartSelection implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationStartSelection} and sets the default values.
     */
    public AutomationStartSelection() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationStartSelection}
     */
    @jakarta.annotation.Nonnull
    public static AutomationStartSelection createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final AutomationStartSelection result = new AutomationStartSelection();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("system".equalsIgnoreCase(mappingValue)) {
                result.setAutomationStartSystemSelection(new AutomationStartSystemSelection());
            } else if ("customer".equalsIgnoreCase(mappingValue)) {
                result.setCustomerEventSelection(new CustomerEventSelection());
            } else if ("instanceActivity".equalsIgnoreCase(mappingValue)) {
                result.setInstanceActivityEventSelection(new InstanceActivityEventSelection());
            }
        }
        return result;
    }
    /**
     * Gets the AutomationStartSystemSelection property value. Composed type representation for type {@link AutomationStartSystemSelection}
     * @return a {@link AutomationStartSystemSelection}
     */
    @jakarta.annotation.Nullable
    public AutomationStartSystemSelection getAutomationStartSystemSelection() {
        return this.backingStore.get("automationStartSystemSelection");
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
        if (this.getAutomationStartSystemSelection() != null) {
            return this.getAutomationStartSystemSelection().getFieldDeserializers();
        } else if (this.getCustomerEventSelection() != null) {
            return this.getCustomerEventSelection().getFieldDeserializers();
        } else if (this.getInstanceActivityEventSelection() != null) {
            return this.getInstanceActivityEventSelection().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the InstanceActivityEventSelection property value. Composed type representation for type {@link InstanceActivityEventSelection}
     * @return a {@link InstanceActivityEventSelection}
     */
    @jakarta.annotation.Nullable
    public InstanceActivityEventSelection getInstanceActivityEventSelection() {
        return this.backingStore.get("instanceActivityEventSelection");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getAutomationStartSystemSelection() != null) {
            writer.writeObjectValue(null, this.getAutomationStartSystemSelection());
        } else if (this.getCustomerEventSelection() != null) {
            writer.writeObjectValue(null, this.getCustomerEventSelection());
        } else if (this.getInstanceActivityEventSelection() != null) {
            writer.writeObjectValue(null, this.getInstanceActivityEventSelection());
        }
    }
    /**
     * Sets the AutomationStartSystemSelection property value. Composed type representation for type {@link AutomationStartSystemSelection}
     * @param value Value to set for the AutomationStartSystemSelection property.
     */
    public void setAutomationStartSystemSelection(@jakarta.annotation.Nullable final AutomationStartSystemSelection value) {
        this.backingStore.set("automationStartSystemSelection", value);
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
     * Sets the InstanceActivityEventSelection property value. Composed type representation for type {@link InstanceActivityEventSelection}
     * @param value Value to set for the InstanceActivityEventSelection property.
     */
    public void setInstanceActivityEventSelection(@jakarta.annotation.Nullable final InstanceActivityEventSelection value) {
        this.backingStore.set("instanceActivityEventSelection", value);
    }
}
