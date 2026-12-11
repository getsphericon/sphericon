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
 * SMTP credentials
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SmtpConfigInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SmtpConfigInput} and sets the default values.
     */
    public SmtpConfigInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SmtpConfigInput}
     */
    @jakarta.annotation.Nonnull
    public static SmtpConfigInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SmtpConfigInput();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("fromName", (n) -> { this.setFromName(n.getObjectValue(SmtpConfigInputFromName::createFromDiscriminatorValue)); });
        deserializerMap.put("host", (n) -> { this.setHost(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SmtpConfigInputKind::forValue)); });
        deserializerMap.put("password", (n) -> { this.setPassword(n.getObjectValue(SmtpConfigInputPassword::createFromDiscriminatorValue)); });
        deserializerMap.put("port", (n) -> { this.setPort(n.getIntegerValue()); });
        deserializerMap.put("username", (n) -> { this.setUsername(n.getObjectValue(SmtpConfigInputUsername::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the from property value. The from property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFrom() {
        return this.backingStore.get("from");
    }
    /**
     * Gets the fromName property value. The fromName property
     * @return a {@link SmtpConfigInputFromName}
     */
    @jakarta.annotation.Nullable
    public SmtpConfigInputFromName getFromName() {
        return this.backingStore.get("fromName");
    }
    /**
     * Gets the host property value. The server&apos;s host name
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getHost() {
        return this.backingStore.get("host");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link SmtpConfigInputKind}
     */
    @jakarta.annotation.Nullable
    public SmtpConfigInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the password property value. The password property
     * @return a {@link SmtpConfigInputPassword}
     */
    @jakarta.annotation.Nullable
    public SmtpConfigInputPassword getPassword() {
        return this.backingStore.get("password");
    }
    /**
     * Gets the port property value. The port property
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getPort() {
        return this.backingStore.get("port");
    }
    /**
     * Gets the username property value. The username property
     * @return a {@link SmtpConfigInputUsername}
     */
    @jakarta.annotation.Nullable
    public SmtpConfigInputUsername getUsername() {
        return this.backingStore.get("username");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("from", this.getFrom());
        writer.writeObjectValue("fromName", this.getFromName());
        writer.writeStringValue("host", this.getHost());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("password", this.getPassword());
        writer.writeIntegerValue("port", this.getPort());
        writer.writeObjectValue("username", this.getUsername());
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
     * Sets the from property value. The from property
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the fromName property value. The fromName property
     * @param value Value to set for the fromName property.
     */
    public void setFromName(@jakarta.annotation.Nullable final SmtpConfigInputFromName value) {
        this.backingStore.set("fromName", value);
    }
    /**
     * Sets the host property value. The server&apos;s host name
     * @param value Value to set for the host property.
     */
    public void setHost(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("host", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final SmtpConfigInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the password property value. The password property
     * @param value Value to set for the password property.
     */
    public void setPassword(@jakarta.annotation.Nullable final SmtpConfigInputPassword value) {
        this.backingStore.set("password", value);
    }
    /**
     * Sets the port property value. The port property
     * @param value Value to set for the port property.
     */
    public void setPort(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("port", value);
    }
    /**
     * Sets the username property value. The username property
     * @param value Value to set for the username property.
     */
    public void setUsername(@jakarta.annotation.Nullable final SmtpConfigInputUsername value) {
        this.backingStore.set("username", value);
    }
    /**
     * Composed type wrapper for classes {@link SmtpConfigInputFromNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SmtpConfigInputFromName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SmtpConfigInputFromName} and sets the default values.
         */
        public SmtpConfigInputFromName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SmtpConfigInputFromName}
         */
        @jakarta.annotation.Nonnull
        public static SmtpConfigInputFromName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SmtpConfigInputFromName result = new SmtpConfigInputFromName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSmtpConfigInputFromNameMember1(new SmtpConfigInputFromNameMember1());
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
            if (this.getSmtpConfigInputFromNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSmtpConfigInputFromNameMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SmtpConfigInput_fromNameMember1 property value. Composed type representation for type {@link SmtpConfigInputFromNameMember1}
         * @return a {@link SmtpConfigInputFromNameMember1}
         */
        @jakarta.annotation.Nullable
        public SmtpConfigInputFromNameMember1 getSmtpConfigInputFromNameMember1() {
            return this.backingStore.get("smtpConfigInputFromNameMember1");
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
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getSmtpConfigInputFromNameMember1());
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
         * Sets the SmtpConfigInput_fromNameMember1 property value. Composed type representation for type {@link SmtpConfigInputFromNameMember1}
         * @param value Value to set for the SmtpConfigInput_fromNameMember1 property.
         */
        public void setSmtpConfigInputFromNameMember1(@jakarta.annotation.Nullable final SmtpConfigInputFromNameMember1 value) {
            this.backingStore.set("smtpConfigInputFromNameMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link SmtpConfigInputPasswordMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SmtpConfigInputPassword implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SmtpConfigInputPassword} and sets the default values.
         */
        public SmtpConfigInputPassword() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SmtpConfigInputPassword}
         */
        @jakarta.annotation.Nonnull
        public static SmtpConfigInputPassword createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SmtpConfigInputPassword result = new SmtpConfigInputPassword();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSmtpConfigInputPasswordMember1(new SmtpConfigInputPasswordMember1());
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
            if (this.getSmtpConfigInputPasswordMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSmtpConfigInputPasswordMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SmtpConfigInput_passwordMember1 property value. Composed type representation for type {@link SmtpConfigInputPasswordMember1}
         * @return a {@link SmtpConfigInputPasswordMember1}
         */
        @jakarta.annotation.Nullable
        public SmtpConfigInputPasswordMember1 getSmtpConfigInputPasswordMember1() {
            return this.backingStore.get("smtpConfigInputPasswordMember1");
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
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getSmtpConfigInputPasswordMember1());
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
         * Sets the SmtpConfigInput_passwordMember1 property value. Composed type representation for type {@link SmtpConfigInputPasswordMember1}
         * @param value Value to set for the SmtpConfigInput_passwordMember1 property.
         */
        public void setSmtpConfigInputPasswordMember1(@jakarta.annotation.Nullable final SmtpConfigInputPasswordMember1 value) {
            this.backingStore.set("smtpConfigInputPasswordMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link SmtpConfigInputUsernameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SmtpConfigInputUsername implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SmtpConfigInputUsername} and sets the default values.
         */
        public SmtpConfigInputUsername() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SmtpConfigInputUsername}
         */
        @jakarta.annotation.Nonnull
        public static SmtpConfigInputUsername createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SmtpConfigInputUsername result = new SmtpConfigInputUsername();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSmtpConfigInputUsernameMember1(new SmtpConfigInputUsernameMember1());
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
            if (this.getSmtpConfigInputUsernameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSmtpConfigInputUsernameMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SmtpConfigInput_usernameMember1 property value. Composed type representation for type {@link SmtpConfigInputUsernameMember1}
         * @return a {@link SmtpConfigInputUsernameMember1}
         */
        @jakarta.annotation.Nullable
        public SmtpConfigInputUsernameMember1 getSmtpConfigInputUsernameMember1() {
            return this.backingStore.get("smtpConfigInputUsernameMember1");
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
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getSmtpConfigInputUsernameMember1());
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
         * Sets the SmtpConfigInput_usernameMember1 property value. Composed type representation for type {@link SmtpConfigInputUsernameMember1}
         * @param value Value to set for the SmtpConfigInput_usernameMember1 property.
         */
        public void setSmtpConfigInputUsernameMember1(@jakarta.annotation.Nullable final SmtpConfigInputUsernameMember1 value) {
            this.backingStore.set("smtpConfigInputUsernameMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
}
