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
 * Composed type wrapper for classes {@link ConnectedSmsConfig}, {@link ConnectedTelegramConfig}, {@link GenericConfig}, {@link TelegramConfig}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class IntegrationConfig implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link IntegrationConfig} and sets the default values.
     */
    public IntegrationConfig() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link IntegrationConfig}
     */
    @jakarta.annotation.Nonnull
    public static IntegrationConfig createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final IntegrationConfig result = new IntegrationConfig();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("connectedSms".equalsIgnoreCase(mappingValue)) {
                result.setConnectedSmsConfig(new ConnectedSmsConfig());
            } else if ("connectedTelegram".equalsIgnoreCase(mappingValue)) {
                result.setConnectedTelegramConfig(new ConnectedTelegramConfig());
            } else if ("generic".equalsIgnoreCase(mappingValue)) {
                result.setGenericConfig(new GenericConfig());
            } else if ("telegram".equalsIgnoreCase(mappingValue)) {
                result.setTelegramConfig(new TelegramConfig());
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
     * Gets the ConnectedSmsConfig property value. Composed type representation for type {@link ConnectedSmsConfig}
     * @return a {@link ConnectedSmsConfig}
     */
    @jakarta.annotation.Nullable
    public ConnectedSmsConfig getConnectedSmsConfig() {
        return this.backingStore.get("connectedSmsConfig");
    }
    /**
     * Gets the ConnectedTelegramConfig property value. Composed type representation for type {@link ConnectedTelegramConfig}
     * @return a {@link ConnectedTelegramConfig}
     */
    @jakarta.annotation.Nullable
    public ConnectedTelegramConfig getConnectedTelegramConfig() {
        return this.backingStore.get("connectedTelegramConfig");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getConnectedSmsConfig() != null) {
            return this.getConnectedSmsConfig().getFieldDeserializers();
        } else if (this.getConnectedTelegramConfig() != null) {
            return this.getConnectedTelegramConfig().getFieldDeserializers();
        } else if (this.getGenericConfig() != null) {
            return this.getGenericConfig().getFieldDeserializers();
        } else if (this.getTelegramConfig() != null) {
            return this.getTelegramConfig().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the GenericConfig property value. Composed type representation for type {@link GenericConfig}
     * @return a {@link GenericConfig}
     */
    @jakarta.annotation.Nullable
    public GenericConfig getGenericConfig() {
        return this.backingStore.get("genericConfig");
    }
    /**
     * Gets the TelegramConfig property value. Composed type representation for type {@link TelegramConfig}
     * @return a {@link TelegramConfig}
     */
    @jakarta.annotation.Nullable
    public TelegramConfig getTelegramConfig() {
        return this.backingStore.get("telegramConfig");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getConnectedSmsConfig() != null) {
            writer.writeObjectValue(null, this.getConnectedSmsConfig());
        } else if (this.getConnectedTelegramConfig() != null) {
            writer.writeObjectValue(null, this.getConnectedTelegramConfig());
        } else if (this.getGenericConfig() != null) {
            writer.writeObjectValue(null, this.getGenericConfig());
        } else if (this.getTelegramConfig() != null) {
            writer.writeObjectValue(null, this.getTelegramConfig());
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
     * Sets the ConnectedSmsConfig property value. Composed type representation for type {@link ConnectedSmsConfig}
     * @param value Value to set for the ConnectedSmsConfig property.
     */
    public void setConnectedSmsConfig(@jakarta.annotation.Nullable final ConnectedSmsConfig value) {
        this.backingStore.set("connectedSmsConfig", value);
    }
    /**
     * Sets the ConnectedTelegramConfig property value. Composed type representation for type {@link ConnectedTelegramConfig}
     * @param value Value to set for the ConnectedTelegramConfig property.
     */
    public void setConnectedTelegramConfig(@jakarta.annotation.Nullable final ConnectedTelegramConfig value) {
        this.backingStore.set("connectedTelegramConfig", value);
    }
    /**
     * Sets the GenericConfig property value. Composed type representation for type {@link GenericConfig}
     * @param value Value to set for the GenericConfig property.
     */
    public void setGenericConfig(@jakarta.annotation.Nullable final GenericConfig value) {
        this.backingStore.set("genericConfig", value);
    }
    /**
     * Sets the TelegramConfig property value. Composed type representation for type {@link TelegramConfig}
     * @param value Value to set for the TelegramConfig property.
     */
    public void setTelegramConfig(@jakarta.annotation.Nullable final TelegramConfig value) {
        this.backingStore.set("telegramConfig", value);
    }
}
