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
 * Composed type wrapper for classes {@link AutomationWaitSystemSelectionInput}, {@link CustomerEventSelectionInput}, {@link InstanceActivityEventSelectionInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationWaitSelectionInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationWaitSelectionInput} and sets the default values.
     */
    public AutomationWaitSelectionInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationWaitSelectionInput}
     */
    @jakarta.annotation.Nonnull
    public static AutomationWaitSelectionInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final AutomationWaitSelectionInput result = new AutomationWaitSelectionInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("system".equalsIgnoreCase(mappingValue)) {
                result.setAutomationWaitSystemSelectionInput(new AutomationWaitSystemSelectionInput());
            } else if ("customer".equalsIgnoreCase(mappingValue)) {
                result.setCustomerEventSelectionInput(new CustomerEventSelectionInput());
            } else if ("instanceActivity".equalsIgnoreCase(mappingValue)) {
                result.setInstanceActivityEventSelectionInput(new InstanceActivityEventSelectionInput());
            }
        }
        return result;
    }
    /**
     * Gets the AutomationWaitSystemSelectionInput property value. Composed type representation for type {@link AutomationWaitSystemSelectionInput}
     * @return a {@link AutomationWaitSystemSelectionInput}
     */
    @jakarta.annotation.Nullable
    public AutomationWaitSystemSelectionInput getAutomationWaitSystemSelectionInput() {
        return this.backingStore.get("automationWaitSystemSelectionInput");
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
     * Gets the CustomerEventSelectionInput property value. Composed type representation for type {@link CustomerEventSelectionInput}
     * @return a {@link CustomerEventSelectionInput}
     */
    @jakarta.annotation.Nullable
    public CustomerEventSelectionInput getCustomerEventSelectionInput() {
        return this.backingStore.get("customerEventSelectionInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getAutomationWaitSystemSelectionInput() != null) {
            return this.getAutomationWaitSystemSelectionInput().getFieldDeserializers();
        } else if (this.getCustomerEventSelectionInput() != null) {
            return this.getCustomerEventSelectionInput().getFieldDeserializers();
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
        if (this.getAutomationWaitSystemSelectionInput() != null) {
            writer.writeObjectValue(null, this.getAutomationWaitSystemSelectionInput());
        } else if (this.getCustomerEventSelectionInput() != null) {
            writer.writeObjectValue(null, this.getCustomerEventSelectionInput());
        } else if (this.getInstanceActivityEventSelectionInput() != null) {
            writer.writeObjectValue(null, this.getInstanceActivityEventSelectionInput());
        }
    }
    /**
     * Sets the AutomationWaitSystemSelectionInput property value. Composed type representation for type {@link AutomationWaitSystemSelectionInput}
     * @param value Value to set for the AutomationWaitSystemSelectionInput property.
     */
    public void setAutomationWaitSystemSelectionInput(@jakarta.annotation.Nullable final AutomationWaitSystemSelectionInput value) {
        this.backingStore.set("automationWaitSystemSelectionInput", value);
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
     * Sets the CustomerEventSelectionInput property value. Composed type representation for type {@link CustomerEventSelectionInput}
     * @param value Value to set for the CustomerEventSelectionInput property.
     */
    public void setCustomerEventSelectionInput(@jakarta.annotation.Nullable final CustomerEventSelectionInput value) {
        this.backingStore.set("customerEventSelectionInput", value);
    }
    /**
     * Sets the InstanceActivityEventSelectionInput property value. Composed type representation for type {@link InstanceActivityEventSelectionInput}
     * @param value Value to set for the InstanceActivityEventSelectionInput property.
     */
    public void setInstanceActivityEventSelectionInput(@jakarta.annotation.Nullable final InstanceActivityEventSelectionInput value) {
        this.backingStore.set("instanceActivityEventSelectionInput", value);
    }
}
