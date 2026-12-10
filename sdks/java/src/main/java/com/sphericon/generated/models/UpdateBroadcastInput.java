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
 * Composed type wrapper for classes {@link UpdateEmailBroadcastInput}, {@link UpdateSmsBroadcastInput}, {@link UpdateTelegramBroadcastInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UpdateBroadcastInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link UpdateBroadcastInput} and sets the default values.
     */
    public UpdateBroadcastInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link UpdateBroadcastInput}
     */
    @jakarta.annotation.Nonnull
    public static UpdateBroadcastInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final UpdateBroadcastInput result = new UpdateBroadcastInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("channel");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("email".equalsIgnoreCase(mappingValue)) {
                result.setUpdateEmailBroadcastInput(new UpdateEmailBroadcastInput());
            } else if ("sms".equalsIgnoreCase(mappingValue)) {
                result.setUpdateSmsBroadcastInput(new UpdateSmsBroadcastInput());
            } else if ("telegram".equalsIgnoreCase(mappingValue)) {
                result.setUpdateTelegramBroadcastInput(new UpdateTelegramBroadcastInput());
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
        if (this.getUpdateEmailBroadcastInput() != null) {
            return this.getUpdateEmailBroadcastInput().getFieldDeserializers();
        } else if (this.getUpdateSmsBroadcastInput() != null) {
            return this.getUpdateSmsBroadcastInput().getFieldDeserializers();
        } else if (this.getUpdateTelegramBroadcastInput() != null) {
            return this.getUpdateTelegramBroadcastInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the UpdateEmailBroadcastInput property value. Composed type representation for type {@link UpdateEmailBroadcastInput}
     * @return a {@link UpdateEmailBroadcastInput}
     */
    @jakarta.annotation.Nullable
    public UpdateEmailBroadcastInput getUpdateEmailBroadcastInput() {
        return this.backingStore.get("updateEmailBroadcastInput");
    }
    /**
     * Gets the UpdateSmsBroadcastInput property value. Composed type representation for type {@link UpdateSmsBroadcastInput}
     * @return a {@link UpdateSmsBroadcastInput}
     */
    @jakarta.annotation.Nullable
    public UpdateSmsBroadcastInput getUpdateSmsBroadcastInput() {
        return this.backingStore.get("updateSmsBroadcastInput");
    }
    /**
     * Gets the UpdateTelegramBroadcastInput property value. Composed type representation for type {@link UpdateTelegramBroadcastInput}
     * @return a {@link UpdateTelegramBroadcastInput}
     */
    @jakarta.annotation.Nullable
    public UpdateTelegramBroadcastInput getUpdateTelegramBroadcastInput() {
        return this.backingStore.get("updateTelegramBroadcastInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getUpdateEmailBroadcastInput() != null) {
            writer.writeObjectValue(null, this.getUpdateEmailBroadcastInput());
        } else if (this.getUpdateSmsBroadcastInput() != null) {
            writer.writeObjectValue(null, this.getUpdateSmsBroadcastInput());
        } else if (this.getUpdateTelegramBroadcastInput() != null) {
            writer.writeObjectValue(null, this.getUpdateTelegramBroadcastInput());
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
     * Sets the UpdateEmailBroadcastInput property value. Composed type representation for type {@link UpdateEmailBroadcastInput}
     * @param value Value to set for the UpdateEmailBroadcastInput property.
     */
    public void setUpdateEmailBroadcastInput(@jakarta.annotation.Nullable final UpdateEmailBroadcastInput value) {
        this.backingStore.set("updateEmailBroadcastInput", value);
    }
    /**
     * Sets the UpdateSmsBroadcastInput property value. Composed type representation for type {@link UpdateSmsBroadcastInput}
     * @param value Value to set for the UpdateSmsBroadcastInput property.
     */
    public void setUpdateSmsBroadcastInput(@jakarta.annotation.Nullable final UpdateSmsBroadcastInput value) {
        this.backingStore.set("updateSmsBroadcastInput", value);
    }
    /**
     * Sets the UpdateTelegramBroadcastInput property value. Composed type representation for type {@link UpdateTelegramBroadcastInput}
     * @param value Value to set for the UpdateTelegramBroadcastInput property.
     */
    public void setUpdateTelegramBroadcastInput(@jakarta.annotation.Nullable final UpdateTelegramBroadcastInput value) {
        this.backingStore.set("updateTelegramBroadcastInput", value);
    }
}
