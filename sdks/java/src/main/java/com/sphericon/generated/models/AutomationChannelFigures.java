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
 * Composed type wrapper for classes {@link AutomationEmailFigures}, {@link AutomationSmsFigures}, {@link AutomationTelegramFigures}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationChannelFigures implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationChannelFigures} and sets the default values.
     */
    public AutomationChannelFigures() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationChannelFigures}
     */
    @jakarta.annotation.Nonnull
    public static AutomationChannelFigures createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final AutomationChannelFigures result = new AutomationChannelFigures();
        final ParseNode mappingValueNode = parseNode.getChildNode("channel");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("email".equalsIgnoreCase(mappingValue)) {
                result.setAutomationEmailFigures(new AutomationEmailFigures());
            } else if ("sms".equalsIgnoreCase(mappingValue)) {
                result.setAutomationSmsFigures(new AutomationSmsFigures());
            } else if ("telegram".equalsIgnoreCase(mappingValue)) {
                result.setAutomationTelegramFigures(new AutomationTelegramFigures());
            }
        }
        return result;
    }
    /**
     * Gets the AutomationEmailFigures property value. Composed type representation for type {@link AutomationEmailFigures}
     * @return a {@link AutomationEmailFigures}
     */
    @jakarta.annotation.Nullable
    public AutomationEmailFigures getAutomationEmailFigures() {
        return this.backingStore.get("automationEmailFigures");
    }
    /**
     * Gets the AutomationSmsFigures property value. Composed type representation for type {@link AutomationSmsFigures}
     * @return a {@link AutomationSmsFigures}
     */
    @jakarta.annotation.Nullable
    public AutomationSmsFigures getAutomationSmsFigures() {
        return this.backingStore.get("automationSmsFigures");
    }
    /**
     * Gets the AutomationTelegramFigures property value. Composed type representation for type {@link AutomationTelegramFigures}
     * @return a {@link AutomationTelegramFigures}
     */
    @jakarta.annotation.Nullable
    public AutomationTelegramFigures getAutomationTelegramFigures() {
        return this.backingStore.get("automationTelegramFigures");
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
        if (this.getAutomationEmailFigures() != null) {
            return this.getAutomationEmailFigures().getFieldDeserializers();
        } else if (this.getAutomationSmsFigures() != null) {
            return this.getAutomationSmsFigures().getFieldDeserializers();
        } else if (this.getAutomationTelegramFigures() != null) {
            return this.getAutomationTelegramFigures().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getAutomationEmailFigures() != null) {
            writer.writeObjectValue(null, this.getAutomationEmailFigures());
        } else if (this.getAutomationSmsFigures() != null) {
            writer.writeObjectValue(null, this.getAutomationSmsFigures());
        } else if (this.getAutomationTelegramFigures() != null) {
            writer.writeObjectValue(null, this.getAutomationTelegramFigures());
        }
    }
    /**
     * Sets the AutomationEmailFigures property value. Composed type representation for type {@link AutomationEmailFigures}
     * @param value Value to set for the AutomationEmailFigures property.
     */
    public void setAutomationEmailFigures(@jakarta.annotation.Nullable final AutomationEmailFigures value) {
        this.backingStore.set("automationEmailFigures", value);
    }
    /**
     * Sets the AutomationSmsFigures property value. Composed type representation for type {@link AutomationSmsFigures}
     * @param value Value to set for the AutomationSmsFigures property.
     */
    public void setAutomationSmsFigures(@jakarta.annotation.Nullable final AutomationSmsFigures value) {
        this.backingStore.set("automationSmsFigures", value);
    }
    /**
     * Sets the AutomationTelegramFigures property value. Composed type representation for type {@link AutomationTelegramFigures}
     * @param value Value to set for the AutomationTelegramFigures property.
     */
    public void setAutomationTelegramFigures(@jakarta.annotation.Nullable final AutomationTelegramFigures value) {
        this.backingStore.set("automationTelegramFigures", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
}
