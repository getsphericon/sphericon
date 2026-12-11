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
 * SES config without the secret access key
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SesConfig implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SesConfig} and sets the default values.
     */
    public SesConfig() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SesConfig}
     */
    @jakarta.annotation.Nonnull
    public static SesConfig createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SesConfig();
    }
    /**
     * Gets the accessKeyIdLast4 property value. Last 4 chars of the access key id, for recognition
     * @return a {@link SesConfigAccessKeyIdLast4}
     */
    @jakarta.annotation.Nullable
    public SesConfigAccessKeyIdLast4 getAccessKeyIdLast4() {
        return this.backingStore.get("accessKeyIdLast4");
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
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the configurationSet property value. The SES configuration set every send names; empty when sends go through the account&apos;s default pool
     * @return a {@link SesConfigurationSetName}
     */
    @jakarta.annotation.Nullable
    public SesConfigurationSetName getConfigurationSet() {
        return this.backingStore.get("configurationSet");
    }
    /**
     * Gets the configurationSetMissing property value. True when SES said, at the last save, that it has no configuration set of that name: SES refuses every message that names it, and a refused message is not sent again, until the set exists. False when no set is named or SES did not answer
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getConfigurationSetMissing() {
        return this.backingStore.get("configurationSetMissing");
    }
    /**
     * Gets the endpoint property value. Custom SES-compatible API endpoint (e.g. a self-hosted gateway); empty for AWS
     * @return a {@link SesConfigEndpoint}
     */
    @jakarta.annotation.Nullable
    public SesConfigEndpoint getEndpoint() {
        return this.backingStore.get("endpoint");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("accessKeyIdLast4", (n) -> { this.setAccessKeyIdLast4(n.getObjectValue(SesConfigAccessKeyIdLast4::createFromDiscriminatorValue)); });
        deserializerMap.put("configurationSet", (n) -> { this.setConfigurationSet(n.getObjectValue(SesConfigurationSetName::createFromDiscriminatorValue)); });
        deserializerMap.put("configurationSetMissing", (n) -> { this.setConfigurationSetMissing(n.getBooleanValue()); });
        deserializerMap.put("endpoint", (n) -> { this.setEndpoint(n.getObjectValue(SesConfigEndpoint::createFromDiscriminatorValue)); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("fromName", (n) -> { this.setFromName(n.getObjectValue(SesConfigFromName::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SesConfigKind::forValue)); });
        deserializerMap.put("region", (n) -> { this.setRegion(n.getStringValue()); });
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
     * @return a {@link SesConfigFromName}
     */
    @jakarta.annotation.Nullable
    public SesConfigFromName getFromName() {
        return this.backingStore.get("fromName");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link SesConfigKind}
     */
    @jakarta.annotation.Nullable
    public SesConfigKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the region property value. The region property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getRegion() {
        return this.backingStore.get("region");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("accessKeyIdLast4", this.getAccessKeyIdLast4());
        writer.writeObjectValue("configurationSet", this.getConfigurationSet());
        writer.writeBooleanValue("configurationSetMissing", this.getConfigurationSetMissing());
        writer.writeObjectValue("endpoint", this.getEndpoint());
        writer.writeStringValue("from", this.getFrom());
        writer.writeObjectValue("fromName", this.getFromName());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("region", this.getRegion());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the accessKeyIdLast4 property value. Last 4 chars of the access key id, for recognition
     * @param value Value to set for the accessKeyIdLast4 property.
     */
    public void setAccessKeyIdLast4(@jakarta.annotation.Nullable final SesConfigAccessKeyIdLast4 value) {
        this.backingStore.set("accessKeyIdLast4", value);
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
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
     * Sets the configurationSet property value. The SES configuration set every send names; empty when sends go through the account&apos;s default pool
     * @param value Value to set for the configurationSet property.
     */
    public void setConfigurationSet(@jakarta.annotation.Nullable final SesConfigurationSetName value) {
        this.backingStore.set("configurationSet", value);
    }
    /**
     * Sets the configurationSetMissing property value. True when SES said, at the last save, that it has no configuration set of that name: SES refuses every message that names it, and a refused message is not sent again, until the set exists. False when no set is named or SES did not answer
     * @param value Value to set for the configurationSetMissing property.
     */
    public void setConfigurationSetMissing(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("configurationSetMissing", value);
    }
    /**
     * Sets the endpoint property value. Custom SES-compatible API endpoint (e.g. a self-hosted gateway); empty for AWS
     * @param value Value to set for the endpoint property.
     */
    public void setEndpoint(@jakarta.annotation.Nullable final SesConfigEndpoint value) {
        this.backingStore.set("endpoint", value);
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
    public void setFromName(@jakarta.annotation.Nullable final SesConfigFromName value) {
        this.backingStore.set("fromName", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final SesConfigKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the region property value. The region property
     * @param value Value to set for the region property.
     */
    public void setRegion(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("region", value);
    }
    /**
     * Composed type wrapper for classes {@link SesConfigAccessKeyIdLast4Member1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SesConfigAccessKeyIdLast4 implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SesConfigAccessKeyIdLast4} and sets the default values.
         */
        public SesConfigAccessKeyIdLast4() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SesConfigAccessKeyIdLast4}
         */
        @jakarta.annotation.Nonnull
        public static SesConfigAccessKeyIdLast4 createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SesConfigAccessKeyIdLast4 result = new SesConfigAccessKeyIdLast4();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSesConfigAccessKeyIdLast4Member1(new SesConfigAccessKeyIdLast4Member1());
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
            if (this.getSesConfigAccessKeyIdLast4Member1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSesConfigAccessKeyIdLast4Member1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SesConfig_accessKeyIdLast4Member1 property value. Composed type representation for type {@link SesConfigAccessKeyIdLast4Member1}
         * @return a {@link SesConfigAccessKeyIdLast4Member1}
         */
        @jakarta.annotation.Nullable
        public SesConfigAccessKeyIdLast4Member1 getSesConfigAccessKeyIdLast4Member1() {
            return this.backingStore.get("sesConfigAccessKeyIdLast4Member1");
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
                writer.writeObjectValue(null, this.getSesConfigAccessKeyIdLast4Member1());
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
         * Sets the SesConfig_accessKeyIdLast4Member1 property value. Composed type representation for type {@link SesConfigAccessKeyIdLast4Member1}
         * @param value Value to set for the SesConfig_accessKeyIdLast4Member1 property.
         */
        public void setSesConfigAccessKeyIdLast4Member1(@jakarta.annotation.Nullable final SesConfigAccessKeyIdLast4Member1 value) {
            this.backingStore.set("sesConfigAccessKeyIdLast4Member1", value);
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
     * Composed type wrapper for classes {@link SesConfigEndpointMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SesConfigEndpoint implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SesConfigEndpoint} and sets the default values.
         */
        public SesConfigEndpoint() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SesConfigEndpoint}
         */
        @jakarta.annotation.Nonnull
        public static SesConfigEndpoint createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SesConfigEndpoint result = new SesConfigEndpoint();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSesConfigEndpointMember1(new SesConfigEndpointMember1());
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
            if (this.getSesConfigEndpointMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSesConfigEndpointMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SesConfig_endpointMember1 property value. Composed type representation for type {@link SesConfigEndpointMember1}
         * @return a {@link SesConfigEndpointMember1}
         */
        @jakarta.annotation.Nullable
        public SesConfigEndpointMember1 getSesConfigEndpointMember1() {
            return this.backingStore.get("sesConfigEndpointMember1");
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
                writer.writeObjectValue(null, this.getSesConfigEndpointMember1());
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
         * Sets the SesConfig_endpointMember1 property value. Composed type representation for type {@link SesConfigEndpointMember1}
         * @param value Value to set for the SesConfig_endpointMember1 property.
         */
        public void setSesConfigEndpointMember1(@jakarta.annotation.Nullable final SesConfigEndpointMember1 value) {
            this.backingStore.set("sesConfigEndpointMember1", value);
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
     * Composed type wrapper for classes {@link SesConfigFromNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SesConfigFromName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SesConfigFromName} and sets the default values.
         */
        public SesConfigFromName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SesConfigFromName}
         */
        @jakarta.annotation.Nonnull
        public static SesConfigFromName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SesConfigFromName result = new SesConfigFromName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSesConfigFromNameMember1(new SesConfigFromNameMember1());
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
            if (this.getSesConfigFromNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSesConfigFromNameMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SesConfig_fromNameMember1 property value. Composed type representation for type {@link SesConfigFromNameMember1}
         * @return a {@link SesConfigFromNameMember1}
         */
        @jakarta.annotation.Nullable
        public SesConfigFromNameMember1 getSesConfigFromNameMember1() {
            return this.backingStore.get("sesConfigFromNameMember1");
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
                writer.writeObjectValue(null, this.getSesConfigFromNameMember1());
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
         * Sets the SesConfig_fromNameMember1 property value. Composed type representation for type {@link SesConfigFromNameMember1}
         * @param value Value to set for the SesConfig_fromNameMember1 property.
         */
        public void setSesConfigFromNameMember1(@jakarta.annotation.Nullable final SesConfigFromNameMember1 value) {
            this.backingStore.set("sesConfigFromNameMember1", value);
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
