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
 * Composed type wrapper for classes {@link CreateSesCompatibleConfigInput}, {@link CreateSesConfigInput}, {@link CreateSmsHttpConfigInput}, {@link CreateTelegramConfigInput}, {@link CreateTwilioApiKeyConfigInput}, {@link CreateTwilioAuthTokenConfigInput}, {@link InboxConfigInput}, {@link SmtpConfigInput}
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
            if ("sesCompatible".equalsIgnoreCase(mappingValue)) {
                result.setCreateSesCompatibleConfigInput(new CreateSesCompatibleConfigInput());
            } else if ("ses".equalsIgnoreCase(mappingValue)) {
                result.setCreateSesConfigInput(new CreateSesConfigInput());
            } else if ("smsHttp".equalsIgnoreCase(mappingValue)) {
                result.setCreateSmsHttpConfigInput(new CreateSmsHttpConfigInput());
            } else if ("telegram".equalsIgnoreCase(mappingValue)) {
                result.setCreateTelegramConfigInput(new CreateTelegramConfigInput());
            } else if ("twilioApiKey".equalsIgnoreCase(mappingValue)) {
                result.setCreateTwilioApiKeyConfigInput(new CreateTwilioApiKeyConfigInput());
            } else if ("twilioAuthToken".equalsIgnoreCase(mappingValue)) {
                result.setCreateTwilioAuthTokenConfigInput(new CreateTwilioAuthTokenConfigInput());
            } else if ("inbox".equalsIgnoreCase(mappingValue)) {
                result.setInboxConfigInput(new InboxConfigInput());
            } else if ("smtp".equalsIgnoreCase(mappingValue)) {
                result.setSmtpConfigInput(new SmtpConfigInput());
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
     * Gets the CreateSesCompatibleConfigInput property value. Composed type representation for type {@link CreateSesCompatibleConfigInput}
     * @return a {@link CreateSesCompatibleConfigInput}
     */
    @jakarta.annotation.Nullable
    public CreateSesCompatibleConfigInput getCreateSesCompatibleConfigInput() {
        return this.backingStore.get("createSesCompatibleConfigInput");
    }
    /**
     * Gets the CreateSesConfigInput property value. Composed type representation for type {@link CreateSesConfigInput}
     * @return a {@link CreateSesConfigInput}
     */
    @jakarta.annotation.Nullable
    public CreateSesConfigInput getCreateSesConfigInput() {
        return this.backingStore.get("createSesConfigInput");
    }
    /**
     * Gets the CreateSmsHttpConfigInput property value. Composed type representation for type {@link CreateSmsHttpConfigInput}
     * @return a {@link CreateSmsHttpConfigInput}
     */
    @jakarta.annotation.Nullable
    public CreateSmsHttpConfigInput getCreateSmsHttpConfigInput() {
        return this.backingStore.get("createSmsHttpConfigInput");
    }
    /**
     * Gets the CreateTelegramConfigInput property value. Composed type representation for type {@link CreateTelegramConfigInput}
     * @return a {@link CreateTelegramConfigInput}
     */
    @jakarta.annotation.Nullable
    public CreateTelegramConfigInput getCreateTelegramConfigInput() {
        return this.backingStore.get("createTelegramConfigInput");
    }
    /**
     * Gets the CreateTwilioApiKeyConfigInput property value. Composed type representation for type {@link CreateTwilioApiKeyConfigInput}
     * @return a {@link CreateTwilioApiKeyConfigInput}
     */
    @jakarta.annotation.Nullable
    public CreateTwilioApiKeyConfigInput getCreateTwilioApiKeyConfigInput() {
        return this.backingStore.get("createTwilioApiKeyConfigInput");
    }
    /**
     * Gets the CreateTwilioAuthTokenConfigInput property value. Composed type representation for type {@link CreateTwilioAuthTokenConfigInput}
     * @return a {@link CreateTwilioAuthTokenConfigInput}
     */
    @jakarta.annotation.Nullable
    public CreateTwilioAuthTokenConfigInput getCreateTwilioAuthTokenConfigInput() {
        return this.backingStore.get("createTwilioAuthTokenConfigInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getCreateSesCompatibleConfigInput() != null) {
            return this.getCreateSesCompatibleConfigInput().getFieldDeserializers();
        } else if (this.getCreateSesConfigInput() != null) {
            return this.getCreateSesConfigInput().getFieldDeserializers();
        } else if (this.getCreateSmsHttpConfigInput() != null) {
            return this.getCreateSmsHttpConfigInput().getFieldDeserializers();
        } else if (this.getCreateTelegramConfigInput() != null) {
            return this.getCreateTelegramConfigInput().getFieldDeserializers();
        } else if (this.getCreateTwilioApiKeyConfigInput() != null) {
            return this.getCreateTwilioApiKeyConfigInput().getFieldDeserializers();
        } else if (this.getCreateTwilioAuthTokenConfigInput() != null) {
            return this.getCreateTwilioAuthTokenConfigInput().getFieldDeserializers();
        } else if (this.getInboxConfigInput() != null) {
            return this.getInboxConfigInput().getFieldDeserializers();
        } else if (this.getSmtpConfigInput() != null) {
            return this.getSmtpConfigInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the InboxConfigInput property value. Composed type representation for type {@link InboxConfigInput}
     * @return a {@link InboxConfigInput}
     */
    @jakarta.annotation.Nullable
    public InboxConfigInput getInboxConfigInput() {
        return this.backingStore.get("inboxConfigInput");
    }
    /**
     * Gets the SmtpConfigInput property value. Composed type representation for type {@link SmtpConfigInput}
     * @return a {@link SmtpConfigInput}
     */
    @jakarta.annotation.Nullable
    public SmtpConfigInput getSmtpConfigInput() {
        return this.backingStore.get("smtpConfigInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getCreateSesCompatibleConfigInput() != null) {
            writer.writeObjectValue(null, this.getCreateSesCompatibleConfigInput());
        } else if (this.getCreateSesConfigInput() != null) {
            writer.writeObjectValue(null, this.getCreateSesConfigInput());
        } else if (this.getCreateSmsHttpConfigInput() != null) {
            writer.writeObjectValue(null, this.getCreateSmsHttpConfigInput());
        } else if (this.getCreateTelegramConfigInput() != null) {
            writer.writeObjectValue(null, this.getCreateTelegramConfigInput());
        } else if (this.getCreateTwilioApiKeyConfigInput() != null) {
            writer.writeObjectValue(null, this.getCreateTwilioApiKeyConfigInput());
        } else if (this.getCreateTwilioAuthTokenConfigInput() != null) {
            writer.writeObjectValue(null, this.getCreateTwilioAuthTokenConfigInput());
        } else if (this.getInboxConfigInput() != null) {
            writer.writeObjectValue(null, this.getInboxConfigInput());
        } else if (this.getSmtpConfigInput() != null) {
            writer.writeObjectValue(null, this.getSmtpConfigInput());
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
     * Sets the CreateSesCompatibleConfigInput property value. Composed type representation for type {@link CreateSesCompatibleConfigInput}
     * @param value Value to set for the CreateSesCompatibleConfigInput property.
     */
    public void setCreateSesCompatibleConfigInput(@jakarta.annotation.Nullable final CreateSesCompatibleConfigInput value) {
        this.backingStore.set("createSesCompatibleConfigInput", value);
    }
    /**
     * Sets the CreateSesConfigInput property value. Composed type representation for type {@link CreateSesConfigInput}
     * @param value Value to set for the CreateSesConfigInput property.
     */
    public void setCreateSesConfigInput(@jakarta.annotation.Nullable final CreateSesConfigInput value) {
        this.backingStore.set("createSesConfigInput", value);
    }
    /**
     * Sets the CreateSmsHttpConfigInput property value. Composed type representation for type {@link CreateSmsHttpConfigInput}
     * @param value Value to set for the CreateSmsHttpConfigInput property.
     */
    public void setCreateSmsHttpConfigInput(@jakarta.annotation.Nullable final CreateSmsHttpConfigInput value) {
        this.backingStore.set("createSmsHttpConfigInput", value);
    }
    /**
     * Sets the CreateTelegramConfigInput property value. Composed type representation for type {@link CreateTelegramConfigInput}
     * @param value Value to set for the CreateTelegramConfigInput property.
     */
    public void setCreateTelegramConfigInput(@jakarta.annotation.Nullable final CreateTelegramConfigInput value) {
        this.backingStore.set("createTelegramConfigInput", value);
    }
    /**
     * Sets the CreateTwilioApiKeyConfigInput property value. Composed type representation for type {@link CreateTwilioApiKeyConfigInput}
     * @param value Value to set for the CreateTwilioApiKeyConfigInput property.
     */
    public void setCreateTwilioApiKeyConfigInput(@jakarta.annotation.Nullable final CreateTwilioApiKeyConfigInput value) {
        this.backingStore.set("createTwilioApiKeyConfigInput", value);
    }
    /**
     * Sets the CreateTwilioAuthTokenConfigInput property value. Composed type representation for type {@link CreateTwilioAuthTokenConfigInput}
     * @param value Value to set for the CreateTwilioAuthTokenConfigInput property.
     */
    public void setCreateTwilioAuthTokenConfigInput(@jakarta.annotation.Nullable final CreateTwilioAuthTokenConfigInput value) {
        this.backingStore.set("createTwilioAuthTokenConfigInput", value);
    }
    /**
     * Sets the InboxConfigInput property value. Composed type representation for type {@link InboxConfigInput}
     * @param value Value to set for the InboxConfigInput property.
     */
    public void setInboxConfigInput(@jakarta.annotation.Nullable final InboxConfigInput value) {
        this.backingStore.set("inboxConfigInput", value);
    }
    /**
     * Sets the SmtpConfigInput property value. Composed type representation for type {@link SmtpConfigInput}
     * @param value Value to set for the SmtpConfigInput property.
     */
    public void setSmtpConfigInput(@jakarta.annotation.Nullable final SmtpConfigInput value) {
        this.backingStore.set("smtpConfigInput", value);
    }
}
