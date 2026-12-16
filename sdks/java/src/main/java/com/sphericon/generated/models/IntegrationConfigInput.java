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
 * Composed type wrapper for classes {@link InboxConfigInput}, {@link SesCompatibleConfigInput}, {@link SesConfigInput}, {@link SmsHttpConfigInput}, {@link SmtpConfigInput}, {@link TelegramConfigInput}, {@link TwilioApiKeyConfigInput}, {@link TwilioAuthTokenConfigInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class IntegrationConfigInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link IntegrationConfigInput} and sets the default values.
     */
    public IntegrationConfigInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link IntegrationConfigInput}
     */
    @jakarta.annotation.Nonnull
    public static IntegrationConfigInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final IntegrationConfigInput result = new IntegrationConfigInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("inbox".equalsIgnoreCase(mappingValue)) {
                result.setInboxConfigInput(new InboxConfigInput());
            } else if ("sesCompatible".equalsIgnoreCase(mappingValue)) {
                result.setSesCompatibleConfigInput(new SesCompatibleConfigInput());
            } else if ("ses".equalsIgnoreCase(mappingValue)) {
                result.setSesConfigInput(new SesConfigInput());
            } else if ("smsHttp".equalsIgnoreCase(mappingValue)) {
                result.setSmsHttpConfigInput(new SmsHttpConfigInput());
            } else if ("smtp".equalsIgnoreCase(mappingValue)) {
                result.setSmtpConfigInput(new SmtpConfigInput());
            } else if ("telegram".equalsIgnoreCase(mappingValue)) {
                result.setTelegramConfigInput(new TelegramConfigInput());
            } else if ("twilioApiKey".equalsIgnoreCase(mappingValue)) {
                result.setTwilioApiKeyConfigInput(new TwilioApiKeyConfigInput());
            } else if ("twilioAuthToken".equalsIgnoreCase(mappingValue)) {
                result.setTwilioAuthTokenConfigInput(new TwilioAuthTokenConfigInput());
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
        if (this.getInboxConfigInput() != null) {
            return this.getInboxConfigInput().getFieldDeserializers();
        } else if (this.getSesCompatibleConfigInput() != null) {
            return this.getSesCompatibleConfigInput().getFieldDeserializers();
        } else if (this.getSesConfigInput() != null) {
            return this.getSesConfigInput().getFieldDeserializers();
        } else if (this.getSmsHttpConfigInput() != null) {
            return this.getSmsHttpConfigInput().getFieldDeserializers();
        } else if (this.getSmtpConfigInput() != null) {
            return this.getSmtpConfigInput().getFieldDeserializers();
        } else if (this.getTelegramConfigInput() != null) {
            return this.getTelegramConfigInput().getFieldDeserializers();
        } else if (this.getTwilioApiKeyConfigInput() != null) {
            return this.getTwilioApiKeyConfigInput().getFieldDeserializers();
        } else if (this.getTwilioAuthTokenConfigInput() != null) {
            return this.getTwilioAuthTokenConfigInput().getFieldDeserializers();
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
     * Gets the SesCompatibleConfigInput property value. Composed type representation for type {@link SesCompatibleConfigInput}
     * @return a {@link SesCompatibleConfigInput}
     */
    @jakarta.annotation.Nullable
    public SesCompatibleConfigInput getSesCompatibleConfigInput() {
        return this.backingStore.get("sesCompatibleConfigInput");
    }
    /**
     * Gets the SesConfigInput property value. Composed type representation for type {@link SesConfigInput}
     * @return a {@link SesConfigInput}
     */
    @jakarta.annotation.Nullable
    public SesConfigInput getSesConfigInput() {
        return this.backingStore.get("sesConfigInput");
    }
    /**
     * Gets the SmsHttpConfigInput property value. Composed type representation for type {@link SmsHttpConfigInput}
     * @return a {@link SmsHttpConfigInput}
     */
    @jakarta.annotation.Nullable
    public SmsHttpConfigInput getSmsHttpConfigInput() {
        return this.backingStore.get("smsHttpConfigInput");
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
     * Gets the TelegramConfigInput property value. Composed type representation for type {@link TelegramConfigInput}
     * @return a {@link TelegramConfigInput}
     */
    @jakarta.annotation.Nullable
    public TelegramConfigInput getTelegramConfigInput() {
        return this.backingStore.get("telegramConfigInput");
    }
    /**
     * Gets the TwilioApiKeyConfigInput property value. Composed type representation for type {@link TwilioApiKeyConfigInput}
     * @return a {@link TwilioApiKeyConfigInput}
     */
    @jakarta.annotation.Nullable
    public TwilioApiKeyConfigInput getTwilioApiKeyConfigInput() {
        return this.backingStore.get("twilioApiKeyConfigInput");
    }
    /**
     * Gets the TwilioAuthTokenConfigInput property value. Composed type representation for type {@link TwilioAuthTokenConfigInput}
     * @return a {@link TwilioAuthTokenConfigInput}
     */
    @jakarta.annotation.Nullable
    public TwilioAuthTokenConfigInput getTwilioAuthTokenConfigInput() {
        return this.backingStore.get("twilioAuthTokenConfigInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getInboxConfigInput() != null) {
            writer.writeObjectValue(null, this.getInboxConfigInput());
        } else if (this.getSesCompatibleConfigInput() != null) {
            writer.writeObjectValue(null, this.getSesCompatibleConfigInput());
        } else if (this.getSesConfigInput() != null) {
            writer.writeObjectValue(null, this.getSesConfigInput());
        } else if (this.getSmsHttpConfigInput() != null) {
            writer.writeObjectValue(null, this.getSmsHttpConfigInput());
        } else if (this.getSmtpConfigInput() != null) {
            writer.writeObjectValue(null, this.getSmtpConfigInput());
        } else if (this.getTelegramConfigInput() != null) {
            writer.writeObjectValue(null, this.getTelegramConfigInput());
        } else if (this.getTwilioApiKeyConfigInput() != null) {
            writer.writeObjectValue(null, this.getTwilioApiKeyConfigInput());
        } else if (this.getTwilioAuthTokenConfigInput() != null) {
            writer.writeObjectValue(null, this.getTwilioAuthTokenConfigInput());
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
     * Sets the InboxConfigInput property value. Composed type representation for type {@link InboxConfigInput}
     * @param value Value to set for the InboxConfigInput property.
     */
    public void setInboxConfigInput(@jakarta.annotation.Nullable final InboxConfigInput value) {
        this.backingStore.set("inboxConfigInput", value);
    }
    /**
     * Sets the SesCompatibleConfigInput property value. Composed type representation for type {@link SesCompatibleConfigInput}
     * @param value Value to set for the SesCompatibleConfigInput property.
     */
    public void setSesCompatibleConfigInput(@jakarta.annotation.Nullable final SesCompatibleConfigInput value) {
        this.backingStore.set("sesCompatibleConfigInput", value);
    }
    /**
     * Sets the SesConfigInput property value. Composed type representation for type {@link SesConfigInput}
     * @param value Value to set for the SesConfigInput property.
     */
    public void setSesConfigInput(@jakarta.annotation.Nullable final SesConfigInput value) {
        this.backingStore.set("sesConfigInput", value);
    }
    /**
     * Sets the SmsHttpConfigInput property value. Composed type representation for type {@link SmsHttpConfigInput}
     * @param value Value to set for the SmsHttpConfigInput property.
     */
    public void setSmsHttpConfigInput(@jakarta.annotation.Nullable final SmsHttpConfigInput value) {
        this.backingStore.set("smsHttpConfigInput", value);
    }
    /**
     * Sets the SmtpConfigInput property value. Composed type representation for type {@link SmtpConfigInput}
     * @param value Value to set for the SmtpConfigInput property.
     */
    public void setSmtpConfigInput(@jakarta.annotation.Nullable final SmtpConfigInput value) {
        this.backingStore.set("smtpConfigInput", value);
    }
    /**
     * Sets the TelegramConfigInput property value. Composed type representation for type {@link TelegramConfigInput}
     * @param value Value to set for the TelegramConfigInput property.
     */
    public void setTelegramConfigInput(@jakarta.annotation.Nullable final TelegramConfigInput value) {
        this.backingStore.set("telegramConfigInput", value);
    }
    /**
     * Sets the TwilioApiKeyConfigInput property value. Composed type representation for type {@link TwilioApiKeyConfigInput}
     * @param value Value to set for the TwilioApiKeyConfigInput property.
     */
    public void setTwilioApiKeyConfigInput(@jakarta.annotation.Nullable final TwilioApiKeyConfigInput value) {
        this.backingStore.set("twilioApiKeyConfigInput", value);
    }
    /**
     * Sets the TwilioAuthTokenConfigInput property value. Composed type representation for type {@link TwilioAuthTokenConfigInput}
     * @param value Value to set for the TwilioAuthTokenConfigInput property.
     */
    public void setTwilioAuthTokenConfigInput(@jakarta.annotation.Nullable final TwilioAuthTokenConfigInput value) {
        this.backingStore.set("twilioAuthTokenConfigInput", value);
    }
}
