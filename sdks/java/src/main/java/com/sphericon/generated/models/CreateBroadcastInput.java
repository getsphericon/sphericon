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
 * Composed type wrapper for classes {@link CreateEmailBroadcastInput}, {@link CreateSmsBroadcastInput}, {@link CreateTelegramBroadcastInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateBroadcastInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateBroadcastInput} and sets the default values.
     */
    public CreateBroadcastInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateBroadcastInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateBroadcastInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final CreateBroadcastInput result = new CreateBroadcastInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("channel");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("email".equalsIgnoreCase(mappingValue)) {
                result.setCreateEmailBroadcastInput(new CreateEmailBroadcastInput());
            } else if ("sms".equalsIgnoreCase(mappingValue)) {
                result.setCreateSmsBroadcastInput(new CreateSmsBroadcastInput());
            } else if ("telegram".equalsIgnoreCase(mappingValue)) {
                result.setCreateTelegramBroadcastInput(new CreateTelegramBroadcastInput());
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
     * Gets the CreateEmailBroadcastInput property value. Composed type representation for type {@link CreateEmailBroadcastInput}
     * @return a {@link CreateEmailBroadcastInput}
     */
    @jakarta.annotation.Nullable
    public CreateEmailBroadcastInput getCreateEmailBroadcastInput() {
        return this.backingStore.get("createEmailBroadcastInput");
    }
    /**
     * Gets the CreateSmsBroadcastInput property value. Composed type representation for type {@link CreateSmsBroadcastInput}
     * @return a {@link CreateSmsBroadcastInput}
     */
    @jakarta.annotation.Nullable
    public CreateSmsBroadcastInput getCreateSmsBroadcastInput() {
        return this.backingStore.get("createSmsBroadcastInput");
    }
    /**
     * Gets the CreateTelegramBroadcastInput property value. Composed type representation for type {@link CreateTelegramBroadcastInput}
     * @return a {@link CreateTelegramBroadcastInput}
     */
    @jakarta.annotation.Nullable
    public CreateTelegramBroadcastInput getCreateTelegramBroadcastInput() {
        return this.backingStore.get("createTelegramBroadcastInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getCreateEmailBroadcastInput() != null) {
            return this.getCreateEmailBroadcastInput().getFieldDeserializers();
        } else if (this.getCreateSmsBroadcastInput() != null) {
            return this.getCreateSmsBroadcastInput().getFieldDeserializers();
        } else if (this.getCreateTelegramBroadcastInput() != null) {
            return this.getCreateTelegramBroadcastInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getCreateEmailBroadcastInput() != null) {
            writer.writeObjectValue(null, this.getCreateEmailBroadcastInput());
        } else if (this.getCreateSmsBroadcastInput() != null) {
            writer.writeObjectValue(null, this.getCreateSmsBroadcastInput());
        } else if (this.getCreateTelegramBroadcastInput() != null) {
            writer.writeObjectValue(null, this.getCreateTelegramBroadcastInput());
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
     * Sets the CreateEmailBroadcastInput property value. Composed type representation for type {@link CreateEmailBroadcastInput}
     * @param value Value to set for the CreateEmailBroadcastInput property.
     */
    public void setCreateEmailBroadcastInput(@jakarta.annotation.Nullable final CreateEmailBroadcastInput value) {
        this.backingStore.set("createEmailBroadcastInput", value);
    }
    /**
     * Sets the CreateSmsBroadcastInput property value. Composed type representation for type {@link CreateSmsBroadcastInput}
     * @param value Value to set for the CreateSmsBroadcastInput property.
     */
    public void setCreateSmsBroadcastInput(@jakarta.annotation.Nullable final CreateSmsBroadcastInput value) {
        this.backingStore.set("createSmsBroadcastInput", value);
    }
    /**
     * Sets the CreateTelegramBroadcastInput property value. Composed type representation for type {@link CreateTelegramBroadcastInput}
     * @param value Value to set for the CreateTelegramBroadcastInput property.
     */
    public void setCreateTelegramBroadcastInput(@jakarta.annotation.Nullable final CreateTelegramBroadcastInput value) {
        this.backingStore.set("createTelegramBroadcastInput", value);
    }
}
