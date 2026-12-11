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
 * An SES-compatible service&apos;s config without the secret access key
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SesCompatibleConfig implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SesCompatibleConfig} and sets the default values.
     */
    public SesCompatibleConfig() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SesCompatibleConfig}
     */
    @jakarta.annotation.Nonnull
    public static SesCompatibleConfig createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SesCompatibleConfig();
    }
    /**
     * Gets the accessKeyIdLast4 property value. Last 4 chars of the access key id, for recognition
     * @return a {@link SesCompatibleConfigAccessKeyIdLast4}
     */
    @jakarta.annotation.Nullable
    public SesCompatibleConfigAccessKeyIdLast4 getAccessKeyIdLast4() {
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
     * Gets the endpoint property value. The service&apos;s API endpoint
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getEndpoint() {
        return this.backingStore.get("endpoint");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("accessKeyIdLast4", (n) -> { this.setAccessKeyIdLast4(n.getObjectValue(SesCompatibleConfigAccessKeyIdLast4::createFromDiscriminatorValue)); });
        deserializerMap.put("configurationSet", (n) -> { this.setConfigurationSet(n.getObjectValue(SesConfigurationSetName::createFromDiscriminatorValue)); });
        deserializerMap.put("configurationSetMissing", (n) -> { this.setConfigurationSetMissing(n.getBooleanValue()); });
        deserializerMap.put("endpoint", (n) -> { this.setEndpoint(n.getStringValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("fromName", (n) -> { this.setFromName(n.getObjectValue(SesCompatibleConfigFromName::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SesCompatibleConfigKind::forValue)); });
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
     * @return a {@link SesCompatibleConfigFromName}
     */
    @jakarta.annotation.Nullable
    public SesCompatibleConfigFromName getFromName() {
        return this.backingStore.get("fromName");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link SesCompatibleConfigKind}
     */
    @jakarta.annotation.Nullable
    public SesCompatibleConfigKind getKind() {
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
        writer.writeStringValue("endpoint", this.getEndpoint());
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
    public void setAccessKeyIdLast4(@jakarta.annotation.Nullable final SesCompatibleConfigAccessKeyIdLast4 value) {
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
     * Sets the endpoint property value. The service&apos;s API endpoint
     * @param value Value to set for the endpoint property.
     */
    public void setEndpoint(@jakarta.annotation.Nullable final String value) {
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
    public void setFromName(@jakarta.annotation.Nullable final SesCompatibleConfigFromName value) {
        this.backingStore.set("fromName", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final SesCompatibleConfigKind value) {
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
     * Composed type wrapper for classes {@link SesCompatibleConfigAccessKeyIdLast4Member1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SesCompatibleConfigAccessKeyIdLast4 implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SesCompatibleConfigAccessKeyIdLast4} and sets the default values.
         */
        public SesCompatibleConfigAccessKeyIdLast4() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SesCompatibleConfigAccessKeyIdLast4}
         */
        @jakarta.annotation.Nonnull
        public static SesCompatibleConfigAccessKeyIdLast4 createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SesCompatibleConfigAccessKeyIdLast4 result = new SesCompatibleConfigAccessKeyIdLast4();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSesCompatibleConfigAccessKeyIdLast4Member1(new SesCompatibleConfigAccessKeyIdLast4Member1());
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
            if (this.getSesCompatibleConfigAccessKeyIdLast4Member1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSesCompatibleConfigAccessKeyIdLast4Member1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SesCompatibleConfig_accessKeyIdLast4Member1 property value. Composed type representation for type {@link SesCompatibleConfigAccessKeyIdLast4Member1}
         * @return a {@link SesCompatibleConfigAccessKeyIdLast4Member1}
         */
        @jakarta.annotation.Nullable
        public SesCompatibleConfigAccessKeyIdLast4Member1 getSesCompatibleConfigAccessKeyIdLast4Member1() {
            return this.backingStore.get("sesCompatibleConfigAccessKeyIdLast4Member1");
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
                writer.writeObjectValue(null, this.getSesCompatibleConfigAccessKeyIdLast4Member1());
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
         * Sets the SesCompatibleConfig_accessKeyIdLast4Member1 property value. Composed type representation for type {@link SesCompatibleConfigAccessKeyIdLast4Member1}
         * @param value Value to set for the SesCompatibleConfig_accessKeyIdLast4Member1 property.
         */
        public void setSesCompatibleConfigAccessKeyIdLast4Member1(@jakarta.annotation.Nullable final SesCompatibleConfigAccessKeyIdLast4Member1 value) {
            this.backingStore.set("sesCompatibleConfigAccessKeyIdLast4Member1", value);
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
     * Composed type wrapper for classes {@link SesCompatibleConfigFromNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SesCompatibleConfigFromName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SesCompatibleConfigFromName} and sets the default values.
         */
        public SesCompatibleConfigFromName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SesCompatibleConfigFromName}
         */
        @jakarta.annotation.Nonnull
        public static SesCompatibleConfigFromName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SesCompatibleConfigFromName result = new SesCompatibleConfigFromName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSesCompatibleConfigFromNameMember1(new SesCompatibleConfigFromNameMember1());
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
            if (this.getSesCompatibleConfigFromNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSesCompatibleConfigFromNameMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SesCompatibleConfig_fromNameMember1 property value. Composed type representation for type {@link SesCompatibleConfigFromNameMember1}
         * @return a {@link SesCompatibleConfigFromNameMember1}
         */
        @jakarta.annotation.Nullable
        public SesCompatibleConfigFromNameMember1 getSesCompatibleConfigFromNameMember1() {
            return this.backingStore.get("sesCompatibleConfigFromNameMember1");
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
                writer.writeObjectValue(null, this.getSesCompatibleConfigFromNameMember1());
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
         * Sets the SesCompatibleConfig_fromNameMember1 property value. Composed type representation for type {@link SesCompatibleConfigFromNameMember1}
         * @param value Value to set for the SesCompatibleConfig_fromNameMember1 property.
         */
        public void setSesCompatibleConfigFromNameMember1(@jakarta.annotation.Nullable final SesCompatibleConfigFromNameMember1 value) {
            this.backingStore.set("sesCompatibleConfigFromNameMember1", value);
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
