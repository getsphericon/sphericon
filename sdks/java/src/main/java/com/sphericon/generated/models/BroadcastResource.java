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
 * Composed type wrapper for classes {@link EmailBroadcastResource}, {@link SmsBroadcastResource}, {@link TelegramBroadcastResource}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BroadcastResource implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BroadcastResource} and sets the default values.
     */
    public BroadcastResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BroadcastResource}
     */
    @jakarta.annotation.Nonnull
    public static BroadcastResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final BroadcastResource result = new BroadcastResource();
        final ParseNode mappingValueNode = parseNode.getChildNode("channel");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("email".equalsIgnoreCase(mappingValue)) {
                result.setEmailBroadcastResource(new EmailBroadcastResource());
            } else if ("sms".equalsIgnoreCase(mappingValue)) {
                result.setSmsBroadcastResource(new SmsBroadcastResource());
            } else if ("telegram".equalsIgnoreCase(mappingValue)) {
                result.setTelegramBroadcastResource(new TelegramBroadcastResource());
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
     * Gets the EmailBroadcastResource property value. Composed type representation for type {@link EmailBroadcastResource}
     * @return a {@link EmailBroadcastResource}
     */
    @jakarta.annotation.Nullable
    public EmailBroadcastResource getEmailBroadcastResource() {
        return this.backingStore.get("emailBroadcastResource");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getEmailBroadcastResource() != null) {
            return this.getEmailBroadcastResource().getFieldDeserializers();
        } else if (this.getSmsBroadcastResource() != null) {
            return this.getSmsBroadcastResource().getFieldDeserializers();
        } else if (this.getTelegramBroadcastResource() != null) {
            return this.getTelegramBroadcastResource().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the SmsBroadcastResource property value. Composed type representation for type {@link SmsBroadcastResource}
     * @return a {@link SmsBroadcastResource}
     */
    @jakarta.annotation.Nullable
    public SmsBroadcastResource getSmsBroadcastResource() {
        return this.backingStore.get("smsBroadcastResource");
    }
    /**
     * Gets the TelegramBroadcastResource property value. Composed type representation for type {@link TelegramBroadcastResource}
     * @return a {@link TelegramBroadcastResource}
     */
    @jakarta.annotation.Nullable
    public TelegramBroadcastResource getTelegramBroadcastResource() {
        return this.backingStore.get("telegramBroadcastResource");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getEmailBroadcastResource() != null) {
            writer.writeObjectValue(null, this.getEmailBroadcastResource());
        } else if (this.getSmsBroadcastResource() != null) {
            writer.writeObjectValue(null, this.getSmsBroadcastResource());
        } else if (this.getTelegramBroadcastResource() != null) {
            writer.writeObjectValue(null, this.getTelegramBroadcastResource());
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
     * Sets the EmailBroadcastResource property value. Composed type representation for type {@link EmailBroadcastResource}
     * @param value Value to set for the EmailBroadcastResource property.
     */
    public void setEmailBroadcastResource(@jakarta.annotation.Nullable final EmailBroadcastResource value) {
        this.backingStore.set("emailBroadcastResource", value);
    }
    /**
     * Sets the SmsBroadcastResource property value. Composed type representation for type {@link SmsBroadcastResource}
     * @param value Value to set for the SmsBroadcastResource property.
     */
    public void setSmsBroadcastResource(@jakarta.annotation.Nullable final SmsBroadcastResource value) {
        this.backingStore.set("smsBroadcastResource", value);
    }
    /**
     * Sets the TelegramBroadcastResource property value. Composed type representation for type {@link TelegramBroadcastResource}
     * @param value Value to set for the TelegramBroadcastResource property.
     */
    public void setTelegramBroadcastResource(@jakarta.annotation.Nullable final TelegramBroadcastResource value) {
        this.backingStore.set("telegramBroadcastResource", value);
    }
}
