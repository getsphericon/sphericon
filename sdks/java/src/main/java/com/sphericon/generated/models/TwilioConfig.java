package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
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
 * A Twilio account without its secret
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TwilioConfig implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TwilioConfig} and sets the default values.
     */
    public TwilioConfig() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TwilioConfig}
     */
    @jakarta.annotation.Nonnull
    public static TwilioConfig createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TwilioConfig();
    }
    /**
     * Gets the accountSid property value. The Account SID
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAccountSid() {
        return this.backingStore.get("accountSid");
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the apiKeySid property value. The API key messages are sent with; null when they are sent with the Auth Token
     * @return a {@link TwilioConfigApiKeySid}
     */
    @jakarta.annotation.Nullable
    public TwilioConfigApiKeySid getApiKeySid() {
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
     * Gets the callbacksSet property value. Whether connecting pointed the sender&apos;s callbacks at the hook. False for an alphanumeric sender ID, which receives nothing, and when the credentials may not change the sender: then paste `hookUrl` into Twilio as the sender&apos;s inbound and status callback
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCallbacksSet() {
        return this.backingStore.get("callbacksSet");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("accountSid", (n) -> { this.setAccountSid(n.getStringValue()); });
        deserializerMap.put("apiKeySid", (n) -> { this.setApiKeySid(n.getObjectValue(TwilioConfigApiKeySid::createFromDiscriminatorValue)); });
        deserializerMap.put("callbacksSet", (n) -> { this.setCallbacksSet(n.getBooleanValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("fromKind", (n) -> { this.setFromKind(n.getEnumValue(SmsFromKind::forValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(TwilioConfigKind::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the from property value. What messages go out from
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFrom() {
        return this.backingStore.get("from");
    }
    /**
     * Gets the fromKind property value. What kind of sender `from` is
     * @return a {@link SmsFromKind}
     */
    @jakarta.annotation.Nullable
    public SmsFromKind getFromKind() {
        return this.backingStore.get("fromKind");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link TwilioConfigKind}
     */
    @jakarta.annotation.Nullable
    public TwilioConfigKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("accountSid", this.getAccountSid());
        writer.writeObjectValue("apiKeySid", this.getApiKeySid());
        writer.writeBooleanValue("callbacksSet", this.getCallbacksSet());
        writer.writeStringValue("from", this.getFrom());
        writer.writeEnumValue("fromKind", this.getFromKind());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the accountSid property value. The Account SID
     * @param value Value to set for the accountSid property.
     */
    public void setAccountSid(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("accountSid", value);
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the apiKeySid property value. The API key messages are sent with; null when they are sent with the Auth Token
     * @param value Value to set for the apiKeySid property.
     */
    public void setApiKeySid(@jakarta.annotation.Nullable final TwilioConfigApiKeySid value) {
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
     * Sets the callbacksSet property value. Whether connecting pointed the sender&apos;s callbacks at the hook. False for an alphanumeric sender ID, which receives nothing, and when the credentials may not change the sender: then paste `hookUrl` into Twilio as the sender&apos;s inbound and status callback
     * @param value Value to set for the callbacksSet property.
     */
    public void setCallbacksSet(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("callbacksSet", value);
    }
    /**
     * Sets the from property value. What messages go out from
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the fromKind property value. What kind of sender `from` is
     * @param value Value to set for the fromKind property.
     */
    public void setFromKind(@jakarta.annotation.Nullable final SmsFromKind value) {
        this.backingStore.set("fromKind", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final TwilioConfigKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link TwilioConfigApiKeySidMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class TwilioConfigApiKeySid implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link TwilioConfigApiKeySid} and sets the default values.
         */
        public TwilioConfigApiKeySid() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link TwilioConfigApiKeySid}
         */
        @jakarta.annotation.Nonnull
        public static TwilioConfigApiKeySid createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final TwilioConfigApiKeySid result = new TwilioConfigApiKeySid();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setTwilioConfigApiKeySidMember1(new TwilioConfigApiKeySidMember1());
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
            if (this.getTwilioConfigApiKeySidMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getTwilioConfigApiKeySidMember1());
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
         * Gets the TwilioConfig_apiKeySidMember1 property value. Composed type representation for type {@link TwilioConfigApiKeySidMember1}
         * @return a {@link TwilioConfigApiKeySidMember1}
         */
        @jakarta.annotation.Nullable
        public TwilioConfigApiKeySidMember1 getTwilioConfigApiKeySidMember1() {
            return this.backingStore.get("twilioConfigApiKeySidMember1");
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
                writer.writeObjectValue(null, this.getTwilioConfigApiKeySidMember1());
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
         * Sets the TwilioConfig_apiKeySidMember1 property value. Composed type representation for type {@link TwilioConfigApiKeySidMember1}
         * @param value Value to set for the TwilioConfig_apiKeySidMember1 property.
         */
        public void setTwilioConfigApiKeySidMember1(@jakarta.annotation.Nullable final TwilioConfigApiKeySidMember1 value) {
            this.backingStore.set("twilioConfigApiKeySidMember1", value);
        }
    }
}
