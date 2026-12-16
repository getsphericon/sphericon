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
 * Composed type wrapper for classes {@link InboxConfig}, {@link SesCompatibleConfig}, {@link SesConfig}, {@link SmsHttpConfig}, {@link SmtpConfig}, {@link TelegramConfig}, {@link TwilioApiKeyConfig}, {@link TwilioAuthTokenConfig}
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
            if ("inbox".equalsIgnoreCase(mappingValue)) {
                result.setInboxConfig(new InboxConfig());
            } else if ("sesCompatible".equalsIgnoreCase(mappingValue)) {
                result.setSesCompatibleConfig(new SesCompatibleConfig());
            } else if ("ses".equalsIgnoreCase(mappingValue)) {
                result.setSesConfig(new SesConfig());
            } else if ("smsHttp".equalsIgnoreCase(mappingValue)) {
                result.setSmsHttpConfig(new SmsHttpConfig());
            } else if ("smtp".equalsIgnoreCase(mappingValue)) {
                result.setSmtpConfig(new SmtpConfig());
            } else if ("telegram".equalsIgnoreCase(mappingValue)) {
                result.setTelegramConfig(new TelegramConfig());
            } else if ("twilioApiKey".equalsIgnoreCase(mappingValue)) {
                result.setTwilioApiKeyConfig(new TwilioApiKeyConfig());
            } else if ("twilioAuthToken".equalsIgnoreCase(mappingValue)) {
                result.setTwilioAuthTokenConfig(new TwilioAuthTokenConfig());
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
        if (this.getInboxConfig() != null) {
            return this.getInboxConfig().getFieldDeserializers();
        } else if (this.getSesCompatibleConfig() != null) {
            return this.getSesCompatibleConfig().getFieldDeserializers();
        } else if (this.getSesConfig() != null) {
            return this.getSesConfig().getFieldDeserializers();
        } else if (this.getSmsHttpConfig() != null) {
            return this.getSmsHttpConfig().getFieldDeserializers();
        } else if (this.getSmtpConfig() != null) {
            return this.getSmtpConfig().getFieldDeserializers();
        } else if (this.getTelegramConfig() != null) {
            return this.getTelegramConfig().getFieldDeserializers();
        } else if (this.getTwilioApiKeyConfig() != null) {
            return this.getTwilioApiKeyConfig().getFieldDeserializers();
        } else if (this.getTwilioAuthTokenConfig() != null) {
            return this.getTwilioAuthTokenConfig().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the InboxConfig property value. Composed type representation for type {@link InboxConfig}
     * @return a {@link InboxConfig}
     */
    @jakarta.annotation.Nullable
    public InboxConfig getInboxConfig() {
        return this.backingStore.get("inboxConfig");
    }
    /**
     * Gets the SesCompatibleConfig property value. Composed type representation for type {@link SesCompatibleConfig}
     * @return a {@link SesCompatibleConfig}
     */
    @jakarta.annotation.Nullable
    public SesCompatibleConfig getSesCompatibleConfig() {
        return this.backingStore.get("sesCompatibleConfig");
    }
    /**
     * Gets the SesConfig property value. Composed type representation for type {@link SesConfig}
     * @return a {@link SesConfig}
     */
    @jakarta.annotation.Nullable
    public SesConfig getSesConfig() {
        return this.backingStore.get("sesConfig");
    }
    /**
     * Gets the SmsHttpConfig property value. Composed type representation for type {@link SmsHttpConfig}
     * @return a {@link SmsHttpConfig}
     */
    @jakarta.annotation.Nullable
    public SmsHttpConfig getSmsHttpConfig() {
        return this.backingStore.get("smsHttpConfig");
    }
    /**
     * Gets the SmtpConfig property value. Composed type representation for type {@link SmtpConfig}
     * @return a {@link SmtpConfig}
     */
    @jakarta.annotation.Nullable
    public SmtpConfig getSmtpConfig() {
        return this.backingStore.get("smtpConfig");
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
     * Gets the TwilioApiKeyConfig property value. Composed type representation for type {@link TwilioApiKeyConfig}
     * @return a {@link TwilioApiKeyConfig}
     */
    @jakarta.annotation.Nullable
    public TwilioApiKeyConfig getTwilioApiKeyConfig() {
        return this.backingStore.get("twilioApiKeyConfig");
    }
    /**
     * Gets the TwilioAuthTokenConfig property value. Composed type representation for type {@link TwilioAuthTokenConfig}
     * @return a {@link TwilioAuthTokenConfig}
     */
    @jakarta.annotation.Nullable
    public TwilioAuthTokenConfig getTwilioAuthTokenConfig() {
        return this.backingStore.get("twilioAuthTokenConfig");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getInboxConfig() != null) {
            writer.writeObjectValue(null, this.getInboxConfig());
        } else if (this.getSesCompatibleConfig() != null) {
            writer.writeObjectValue(null, this.getSesCompatibleConfig());
        } else if (this.getSesConfig() != null) {
            writer.writeObjectValue(null, this.getSesConfig());
        } else if (this.getSmsHttpConfig() != null) {
            writer.writeObjectValue(null, this.getSmsHttpConfig());
        } else if (this.getSmtpConfig() != null) {
            writer.writeObjectValue(null, this.getSmtpConfig());
        } else if (this.getTelegramConfig() != null) {
            writer.writeObjectValue(null, this.getTelegramConfig());
        } else if (this.getTwilioApiKeyConfig() != null) {
            writer.writeObjectValue(null, this.getTwilioApiKeyConfig());
        } else if (this.getTwilioAuthTokenConfig() != null) {
            writer.writeObjectValue(null, this.getTwilioAuthTokenConfig());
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
     * Sets the InboxConfig property value. Composed type representation for type {@link InboxConfig}
     * @param value Value to set for the InboxConfig property.
     */
    public void setInboxConfig(@jakarta.annotation.Nullable final InboxConfig value) {
        this.backingStore.set("inboxConfig", value);
    }
    /**
     * Sets the SesCompatibleConfig property value. Composed type representation for type {@link SesCompatibleConfig}
     * @param value Value to set for the SesCompatibleConfig property.
     */
    public void setSesCompatibleConfig(@jakarta.annotation.Nullable final SesCompatibleConfig value) {
        this.backingStore.set("sesCompatibleConfig", value);
    }
    /**
     * Sets the SesConfig property value. Composed type representation for type {@link SesConfig}
     * @param value Value to set for the SesConfig property.
     */
    public void setSesConfig(@jakarta.annotation.Nullable final SesConfig value) {
        this.backingStore.set("sesConfig", value);
    }
    /**
     * Sets the SmsHttpConfig property value. Composed type representation for type {@link SmsHttpConfig}
     * @param value Value to set for the SmsHttpConfig property.
     */
    public void setSmsHttpConfig(@jakarta.annotation.Nullable final SmsHttpConfig value) {
        this.backingStore.set("smsHttpConfig", value);
    }
    /**
     * Sets the SmtpConfig property value. Composed type representation for type {@link SmtpConfig}
     * @param value Value to set for the SmtpConfig property.
     */
    public void setSmtpConfig(@jakarta.annotation.Nullable final SmtpConfig value) {
        this.backingStore.set("smtpConfig", value);
    }
    /**
     * Sets the TelegramConfig property value. Composed type representation for type {@link TelegramConfig}
     * @param value Value to set for the TelegramConfig property.
     */
    public void setTelegramConfig(@jakarta.annotation.Nullable final TelegramConfig value) {
        this.backingStore.set("telegramConfig", value);
    }
    /**
     * Sets the TwilioApiKeyConfig property value. Composed type representation for type {@link TwilioApiKeyConfig}
     * @param value Value to set for the TwilioApiKeyConfig property.
     */
    public void setTwilioApiKeyConfig(@jakarta.annotation.Nullable final TwilioApiKeyConfig value) {
        this.backingStore.set("twilioApiKeyConfig", value);
    }
    /**
     * Sets the TwilioAuthTokenConfig property value. Composed type representation for type {@link TwilioAuthTokenConfig}
     * @param value Value to set for the TwilioAuthTokenConfig property.
     */
    public void setTwilioAuthTokenConfig(@jakarta.annotation.Nullable final TwilioAuthTokenConfig value) {
        this.backingStore.set("twilioAuthTokenConfig", value);
    }
}
