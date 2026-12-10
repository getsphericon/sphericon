package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * A Workspace&apos;s own Twilio account on the `sms` channel. Saving it reads the sender with the credentials (a wrong or revoked key is a 422) and points the sender&apos;s inbound messages, and a Messaging Service&apos;s delivery reports, at the integration&apos;s hook. The Auth Token that signs Twilio&apos;s callbacks is the `twilio` Preset&apos;s `auth_token` param, kept and rotated apart from these credentials
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TwilioConfigInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TwilioConfigInput} and sets the default values.
     */
    public TwilioConfigInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TwilioConfigInput}
     */
    @jakarta.annotation.Nonnull
    public static TwilioConfigInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TwilioConfigInput();
    }
    /**
     * Gets the accountSid property value. The Account SID (`AC`)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAccountSid() {
        return this.backingStore.get("accountSid");
    }
    /**
     * Gets the apiKeySid property value. An API key&apos;s SID (`SK`) to send with; omit or null to send with the Account SID and its Auth Token
     * @return a {@link TwilioConfigInputApiKeySid}
     */
    @jakarta.annotation.Nullable
    public TwilioConfigInputApiKeySid getApiKeySid() {
        return this.backingStore.get("apiKeySid");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("accountSid", (n) -> { this.setAccountSid(n.getStringValue()); });
        deserializerMap.put("apiKeySid", (n) -> { this.setApiKeySid(n.getObjectValue(TwilioConfigInputApiKeySid::createFromDiscriminatorValue)); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(TwilioConfigInputKind::forValue)); });
        deserializerMap.put("secret", (n) -> { this.setSecret(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the from property value. What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG`)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFrom() {
        return this.backingStore.get("from");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link TwilioConfigInputKind}
     */
    @jakarta.annotation.Nullable
    public TwilioConfigInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the secret property value. The API key&apos;s secret, or the Auth Token when no API key is given. Write-only: blank on an update keeps the stored one while the Account SID and the API key stay the same
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSecret() {
        return this.backingStore.get("secret");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("accountSid", this.getAccountSid());
        writer.writeObjectValue("apiKeySid", this.getApiKeySid());
        writer.writeStringValue("from", this.getFrom());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("secret", this.getSecret());
    }
    /**
     * Sets the accountSid property value. The Account SID (`AC`)
     * @param value Value to set for the accountSid property.
     */
    public void setAccountSid(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("accountSid", value);
    }
    /**
     * Sets the apiKeySid property value. An API key&apos;s SID (`SK`) to send with; omit or null to send with the Account SID and its Auth Token
     * @param value Value to set for the apiKeySid property.
     */
    public void setApiKeySid(@jakarta.annotation.Nullable final TwilioConfigInputApiKeySid value) {
        this.backingStore.set("apiKeySid", value);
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
     * Sets the from property value. What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG`)
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final TwilioConfigInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the secret property value. The API key&apos;s secret, or the Auth Token when no API key is given. Write-only: blank on an update keeps the stored one while the Account SID and the API key stay the same
     * @param value Value to set for the secret property.
     */
    public void setSecret(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("secret", value);
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link TwilioConfigInputApiKeySidMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class TwilioConfigInputApiKeySid implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link TwilioConfigInputApiKeySid} and sets the default values.
         */
        public TwilioConfigInputApiKeySid() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link TwilioConfigInputApiKeySid}
         */
        @jakarta.annotation.Nonnull
        public static TwilioConfigInputApiKeySid createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final TwilioConfigInputApiKeySid result = new TwilioConfigInputApiKeySid();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setTwilioConfigInputApiKeySidMember1(new TwilioConfigInputApiKeySidMember1());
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
            if (this.getTwilioConfigInputApiKeySidMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getTwilioConfigInputApiKeySidMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Gets the TwilioConfigInput_apiKeySidMember1 property value. Composed type representation for type {@link TwilioConfigInputApiKeySidMember1}
         * @return a {@link TwilioConfigInputApiKeySidMember1}
         */
        @jakarta.annotation.Nullable
        public TwilioConfigInputApiKeySidMember1 getTwilioConfigInputApiKeySidMember1() {
            return this.backingStore.get("twilioConfigInputApiKeySidMember1");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getTwilioConfigInputApiKeySidMember1());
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
        /**
         * Sets the TwilioConfigInput_apiKeySidMember1 property value. Composed type representation for type {@link TwilioConfigInputApiKeySidMember1}
         * @param value Value to set for the TwilioConfigInput_apiKeySidMember1 property.
         */
        public void setTwilioConfigInputApiKeySidMember1(@jakarta.annotation.Nullable final TwilioConfigInputApiKeySidMember1 value) {
            this.backingStore.set("twilioConfigInputApiKeySidMember1", value);
        }
    }
}
