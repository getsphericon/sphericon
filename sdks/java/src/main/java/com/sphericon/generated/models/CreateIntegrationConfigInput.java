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
 * Composed type wrapper for classes {@link ConnectedSesConfigInput}, {@link ConnectedSmsConfigInput}, {@link ConnectedSmtpConfigInput}, {@link ConnectedTelegramConfigInput}, {@link GenericConfigInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateIntegrationConfigInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateIntegrationConfigInput} and sets the default values.
     */
    public CreateIntegrationConfigInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateIntegrationConfigInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateIntegrationConfigInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final CreateIntegrationConfigInput result = new CreateIntegrationConfigInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("connectedSes".equalsIgnoreCase(mappingValue)) {
                result.setConnectedSesConfigInput(new ConnectedSesConfigInput());
            } else if ("connectedSms".equalsIgnoreCase(mappingValue)) {
                result.setConnectedSmsConfigInput(new ConnectedSmsConfigInput());
            } else if ("connectedSmtp".equalsIgnoreCase(mappingValue)) {
                result.setConnectedSmtpConfigInput(new ConnectedSmtpConfigInput());
            } else if ("connectedTelegram".equalsIgnoreCase(mappingValue)) {
                result.setConnectedTelegramConfigInput(new ConnectedTelegramConfigInput());
            } else if ("generic".equalsIgnoreCase(mappingValue)) {
                result.setGenericConfigInput(new GenericConfigInput());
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
     * Gets the ConnectedSesConfigInput property value. Composed type representation for type {@link ConnectedSesConfigInput}
     * @return a {@link ConnectedSesConfigInput}
     */
    @jakarta.annotation.Nullable
    public ConnectedSesConfigInput getConnectedSesConfigInput() {
        return this.backingStore.get("connectedSesConfigInput");
    }
    /**
     * Gets the ConnectedSmsConfigInput property value. Composed type representation for type {@link ConnectedSmsConfigInput}
     * @return a {@link ConnectedSmsConfigInput}
     */
    @jakarta.annotation.Nullable
    public ConnectedSmsConfigInput getConnectedSmsConfigInput() {
        return this.backingStore.get("connectedSmsConfigInput");
    }
    /**
     * Gets the ConnectedSmtpConfigInput property value. Composed type representation for type {@link ConnectedSmtpConfigInput}
     * @return a {@link ConnectedSmtpConfigInput}
     */
    @jakarta.annotation.Nullable
    public ConnectedSmtpConfigInput getConnectedSmtpConfigInput() {
        return this.backingStore.get("connectedSmtpConfigInput");
    }
    /**
     * Gets the ConnectedTelegramConfigInput property value. Composed type representation for type {@link ConnectedTelegramConfigInput}
     * @return a {@link ConnectedTelegramConfigInput}
     */
    @jakarta.annotation.Nullable
    public ConnectedTelegramConfigInput getConnectedTelegramConfigInput() {
        return this.backingStore.get("connectedTelegramConfigInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getConnectedSesConfigInput() != null) {
            return this.getConnectedSesConfigInput().getFieldDeserializers();
        } else if (this.getConnectedSmsConfigInput() != null) {
            return this.getConnectedSmsConfigInput().getFieldDeserializers();
        } else if (this.getConnectedSmtpConfigInput() != null) {
            return this.getConnectedSmtpConfigInput().getFieldDeserializers();
        } else if (this.getConnectedTelegramConfigInput() != null) {
            return this.getConnectedTelegramConfigInput().getFieldDeserializers();
        } else if (this.getGenericConfigInput() != null) {
            return this.getGenericConfigInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the GenericConfigInput property value. Composed type representation for type {@link GenericConfigInput}
     * @return a {@link GenericConfigInput}
     */
    @jakarta.annotation.Nullable
    public GenericConfigInput getGenericConfigInput() {
        return this.backingStore.get("genericConfigInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getConnectedSesConfigInput() != null) {
            writer.writeObjectValue(null, this.getConnectedSesConfigInput());
        } else if (this.getConnectedSmsConfigInput() != null) {
            writer.writeObjectValue(null, this.getConnectedSmsConfigInput());
        } else if (this.getConnectedSmtpConfigInput() != null) {
            writer.writeObjectValue(null, this.getConnectedSmtpConfigInput());
        } else if (this.getConnectedTelegramConfigInput() != null) {
            writer.writeObjectValue(null, this.getConnectedTelegramConfigInput());
        } else if (this.getGenericConfigInput() != null) {
            writer.writeObjectValue(null, this.getGenericConfigInput());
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
     * Sets the ConnectedSesConfigInput property value. Composed type representation for type {@link ConnectedSesConfigInput}
     * @param value Value to set for the ConnectedSesConfigInput property.
     */
    public void setConnectedSesConfigInput(@jakarta.annotation.Nullable final ConnectedSesConfigInput value) {
        this.backingStore.set("connectedSesConfigInput", value);
    }
    /**
     * Sets the ConnectedSmsConfigInput property value. Composed type representation for type {@link ConnectedSmsConfigInput}
     * @param value Value to set for the ConnectedSmsConfigInput property.
     */
    public void setConnectedSmsConfigInput(@jakarta.annotation.Nullable final ConnectedSmsConfigInput value) {
        this.backingStore.set("connectedSmsConfigInput", value);
    }
    /**
     * Sets the ConnectedSmtpConfigInput property value. Composed type representation for type {@link ConnectedSmtpConfigInput}
     * @param value Value to set for the ConnectedSmtpConfigInput property.
     */
    public void setConnectedSmtpConfigInput(@jakarta.annotation.Nullable final ConnectedSmtpConfigInput value) {
        this.backingStore.set("connectedSmtpConfigInput", value);
    }
    /**
     * Sets the ConnectedTelegramConfigInput property value. Composed type representation for type {@link ConnectedTelegramConfigInput}
     * @param value Value to set for the ConnectedTelegramConfigInput property.
     */
    public void setConnectedTelegramConfigInput(@jakarta.annotation.Nullable final ConnectedTelegramConfigInput value) {
        this.backingStore.set("connectedTelegramConfigInput", value);
    }
    /**
     * Sets the GenericConfigInput property value. Composed type representation for type {@link GenericConfigInput}
     * @param value Value to set for the GenericConfigInput property.
     */
    public void setGenericConfigInput(@jakarta.annotation.Nullable final GenericConfigInput value) {
        this.backingStore.set("genericConfigInput", value);
    }
}
