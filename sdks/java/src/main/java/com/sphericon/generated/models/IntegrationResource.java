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
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * A sending-provider Integration. Credentials are write-only: the config is returned with secrets redacted.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class IntegrationResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link IntegrationResource} and sets the default values.
     */
    public IntegrationResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link IntegrationResource}
     */
    @jakarta.annotation.Nonnull
    public static IntegrationResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new IntegrationResource();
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
     * Gets the channel property value. Delivery channel
     * @return a {@link IntegrationChannel}
     */
    @jakarta.annotation.Nullable
    public IntegrationChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the config property value. Provider config (secrets redacted)
     * @return a {@link IntegrationConfig}
     */
    @jakarta.annotation.Nullable
    public IntegrationConfig getConfig() {
        return this.backingStore.get("config");
    }
    /**
     * Gets the createdAt property value. Creation timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the discardedAt property value. When the integration was deleted (discarded); null while it is kept. A deleted integration is no longer listed, is read-only and cannot be restored, but stays readable by id for the history that names it; it is never the default, takes no new work, and its hook still reads the provider&apos;s callbacks.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getDiscardedAt() {
        return this.backingStore.get("discardedAt");
    }
    /**
     * Gets the enabled property value. Whether this integration may be used for sending
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getEnabled() {
        return this.backingStore.get("enabled");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(18);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(IntegrationChannel::forValue)); });
        deserializerMap.put("config", (n) -> { this.setConfig(n.getObjectValue(IntegrationConfig::createFromDiscriminatorValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("discardedAt", (n) -> { this.setDiscardedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("enabled", (n) -> { this.setEnabled(n.getBooleanValue()); });
        deserializerMap.put("hookUrl", (n) -> { this.setHookUrl(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("isDefault", (n) -> { this.setIsDefault(n.getBooleanValue()); });
        deserializerMap.put("maxPerDay", (n) -> { this.setMaxPerDay(n.getObjectValue(IntegrationResourceMaxPerDay::createFromDiscriminatorValue)); });
        deserializerMap.put("maxPerSecond", (n) -> { this.setMaxPerSecond(n.getObjectValue(IntegrationResourceMaxPerSecond::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("params", (n) -> { this.setParams(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("preset", (n) -> { this.setPreset(n.getObjectValue(IntegrationResourcePreset::createFromDiscriminatorValue)); });
        deserializerMap.put("provider", (n) -> { this.setProvider(n.getEnumValue(IntegrationProvider::forValue)); });
        deserializerMap.put("providerLimit", (n) -> { this.setProviderLimit(n.getObjectValue(ProviderLimitStatus::createFromDiscriminatorValue)); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("secretsRetiring", (n) -> { this.setSecretsRetiring(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the hookUrl property value. Where the provider posts this Integration&apos;s callbacks: paste it into the provider. The key in it is an address, not the authentication (the Preset&apos;s signature or secret is)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getHookUrl() {
        return this.backingStore.get("hookUrl");
    }
    /**
     * Gets the id property value. Unique identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the isDefault property value. Whether this is the default provider for its channel
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getIsDefault() {
        return this.backingStore.get("isDefault");
    }
    /**
     * Gets the maxPerDay property value. Provider limit set on the Integration: most messages per rolling 24 hours; null means none
     * @return a {@link IntegrationResourceMaxPerDay}
     */
    @jakarta.annotation.Nullable
    public IntegrationResourceMaxPerDay getMaxPerDay() {
        return this.backingStore.get("maxPerDay");
    }
    /**
     * Gets the maxPerSecond property value. Provider limit set on the Integration: most messages per second; null means none
     * @return a {@link IntegrationResourceMaxPerSecond}
     */
    @jakarta.annotation.Nullable
    public IntegrationResourceMaxPerSecond getMaxPerSecond() {
        return this.backingStore.get("maxPerSecond");
    }
    /**
     * Gets the name property value. Human-readable label
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the params property value. The Preset&apos;s params as saved. A secret param (`writeOnly` in the Preset&apos;s schema) is shown as `********`, never its value
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getParams() {
        return this.backingStore.get("params");
    }
    /**
     * Gets the preset property value. The Preset this Integration&apos;s provider callbacks are read with; null when it receives none
     * @return a {@link IntegrationResourcePreset}
     */
    @jakarta.annotation.Nullable
    public IntegrationResourcePreset getPreset() {
        return this.backingStore.get("preset");
    }
    /**
     * Gets the provider property value. Concrete provider
     * @return a {@link IntegrationProvider}
     */
    @jakarta.annotation.Nullable
    public IntegrationProvider getProvider() {
        return this.backingStore.get("provider");
    }
    /**
     * Gets the providerLimit property value. The Provider limit as enforced and 24-hour usage
     * @return a {@link ProviderLimitStatus}
     */
    @jakarta.annotation.Nullable
    public ProviderLimitStatus getProviderLimit() {
        return this.backingStore.get("providerLimit");
    }
    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer&apos;s `ETag`: an update names it in `If-Match`. A provider&apos;s reading of the integration (its quota, standing and refusal) does not move it
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
    }
    /**
     * Gets the secretsRetiring property value. Names of the secret params that are rotating: a retiring value is still accepted beside the current one
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getSecretsRetiring() {
        return this.backingStore.get("secretsRetiring");
    }
    /**
     * Gets the updatedAt property value. Last update timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getUpdatedAt() {
        return this.backingStore.get("updatedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("config", this.getConfig());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("discardedAt", this.getDiscardedAt());
        writer.writeBooleanValue("enabled", this.getEnabled());
        writer.writeStringValue("hookUrl", this.getHookUrl());
        writer.writeStringValue("id", this.getId());
        writer.writeBooleanValue("isDefault", this.getIsDefault());
        writer.writeObjectValue("maxPerDay", this.getMaxPerDay());
        writer.writeObjectValue("maxPerSecond", this.getMaxPerSecond());
        writer.writeStringValue("name", this.getName());
        writer.writeObjectValue("params", this.getParams());
        writer.writeObjectValue("preset", this.getPreset());
        writer.writeEnumValue("provider", this.getProvider());
        writer.writeObjectValue("providerLimit", this.getProviderLimit());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeCollectionOfPrimitiveValues("secretsRetiring", this.getSecretsRetiring());
        writer.writeOffsetDateTimeValue("updatedAt", this.getUpdatedAt());
        writer.writeAdditionalData(this.getAdditionalData());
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
     * Sets the channel property value. Delivery channel
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final IntegrationChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the config property value. Provider config (secrets redacted)
     * @param value Value to set for the config property.
     */
    public void setConfig(@jakarta.annotation.Nullable final IntegrationConfig value) {
        this.backingStore.set("config", value);
    }
    /**
     * Sets the createdAt property value. Creation timestamp
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the discardedAt property value. When the integration was deleted (discarded); null while it is kept. A deleted integration is no longer listed, is read-only and cannot be restored, but stays readable by id for the history that names it; it is never the default, takes no new work, and its hook still reads the provider&apos;s callbacks.
     * @param value Value to set for the discardedAt property.
     */
    public void setDiscardedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("discardedAt", value);
    }
    /**
     * Sets the enabled property value. Whether this integration may be used for sending
     * @param value Value to set for the enabled property.
     */
    public void setEnabled(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("enabled", value);
    }
    /**
     * Sets the hookUrl property value. Where the provider posts this Integration&apos;s callbacks: paste it into the provider. The key in it is an address, not the authentication (the Preset&apos;s signature or secret is)
     * @param value Value to set for the hookUrl property.
     */
    public void setHookUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("hookUrl", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the isDefault property value. Whether this is the default provider for its channel
     * @param value Value to set for the isDefault property.
     */
    public void setIsDefault(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("isDefault", value);
    }
    /**
     * Sets the maxPerDay property value. Provider limit set on the Integration: most messages per rolling 24 hours; null means none
     * @param value Value to set for the maxPerDay property.
     */
    public void setMaxPerDay(@jakarta.annotation.Nullable final IntegrationResourceMaxPerDay value) {
        this.backingStore.set("maxPerDay", value);
    }
    /**
     * Sets the maxPerSecond property value. Provider limit set on the Integration: most messages per second; null means none
     * @param value Value to set for the maxPerSecond property.
     */
    public void setMaxPerSecond(@jakarta.annotation.Nullable final IntegrationResourceMaxPerSecond value) {
        this.backingStore.set("maxPerSecond", value);
    }
    /**
     * Sets the name property value. Human-readable label
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the params property value. The Preset&apos;s params as saved. A secret param (`writeOnly` in the Preset&apos;s schema) is shown as `********`, never its value
     * @param value Value to set for the params property.
     */
    public void setParams(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("params", value);
    }
    /**
     * Sets the preset property value. The Preset this Integration&apos;s provider callbacks are read with; null when it receives none
     * @param value Value to set for the preset property.
     */
    public void setPreset(@jakarta.annotation.Nullable final IntegrationResourcePreset value) {
        this.backingStore.set("preset", value);
    }
    /**
     * Sets the provider property value. Concrete provider
     * @param value Value to set for the provider property.
     */
    public void setProvider(@jakarta.annotation.Nullable final IntegrationProvider value) {
        this.backingStore.set("provider", value);
    }
    /**
     * Sets the providerLimit property value. The Provider limit as enforced and 24-hour usage
     * @param value Value to set for the providerLimit property.
     */
    public void setProviderLimit(@jakarta.annotation.Nullable final ProviderLimitStatus value) {
        this.backingStore.set("providerLimit", value);
    }
    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer&apos;s `ETag`: an update names it in `If-Match`. A provider&apos;s reading of the integration (its quota, standing and refusal) does not move it
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the secretsRetiring property value. Names of the secret params that are rotating: a retiring value is still accepted beside the current one
     * @param value Value to set for the secretsRetiring property.
     */
    public void setSecretsRetiring(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("secretsRetiring", value);
    }
    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
    /**
     * Composed type wrapper for classes {@link Integer}, {@link IntegrationResourceMaxPerDayMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class IntegrationResourceMaxPerDay implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link IntegrationResourceMaxPerDay} and sets the default values.
         */
        public IntegrationResourceMaxPerDay() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link IntegrationResourceMaxPerDay}
         */
        @jakarta.annotation.Nonnull
        public static IntegrationResourceMaxPerDay createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final IntegrationResourceMaxPerDay result = new IntegrationResourceMaxPerDay();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setIntegrationResourceMaxPerDayMember1(new IntegrationResourceMaxPerDayMember1());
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
            if (this.getIntegrationResourceMaxPerDayMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getIntegrationResourceMaxPerDayMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Gets the IntegrationResource_maxPerDayMember1 property value. Composed type representation for type {@link IntegrationResourceMaxPerDayMember1}
         * @return a {@link IntegrationResourceMaxPerDayMember1}
         */
        @jakarta.annotation.Nullable
        public IntegrationResourceMaxPerDayMember1 getIntegrationResourceMaxPerDayMember1() {
            return this.backingStore.get("integrationResourceMaxPerDayMember1");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getIntegrationResourceMaxPerDayMember1());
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
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
        /**
         * Sets the IntegrationResource_maxPerDayMember1 property value. Composed type representation for type {@link IntegrationResourceMaxPerDayMember1}
         * @param value Value to set for the IntegrationResource_maxPerDayMember1 property.
         */
        public void setIntegrationResourceMaxPerDayMember1(@jakarta.annotation.Nullable final IntegrationResourceMaxPerDayMember1 value) {
            this.backingStore.set("integrationResourceMaxPerDayMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link Integer}, {@link IntegrationResourceMaxPerSecondMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class IntegrationResourceMaxPerSecond implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link IntegrationResourceMaxPerSecond} and sets the default values.
         */
        public IntegrationResourceMaxPerSecond() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link IntegrationResourceMaxPerSecond}
         */
        @jakarta.annotation.Nonnull
        public static IntegrationResourceMaxPerSecond createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final IntegrationResourceMaxPerSecond result = new IntegrationResourceMaxPerSecond();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setIntegrationResourceMaxPerSecondMember1(new IntegrationResourceMaxPerSecondMember1());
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
            if (this.getIntegrationResourceMaxPerSecondMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getIntegrationResourceMaxPerSecondMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Gets the IntegrationResource_maxPerSecondMember1 property value. Composed type representation for type {@link IntegrationResourceMaxPerSecondMember1}
         * @return a {@link IntegrationResourceMaxPerSecondMember1}
         */
        @jakarta.annotation.Nullable
        public IntegrationResourceMaxPerSecondMember1 getIntegrationResourceMaxPerSecondMember1() {
            return this.backingStore.get("integrationResourceMaxPerSecondMember1");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getIntegrationResourceMaxPerSecondMember1());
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
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
        /**
         * Sets the IntegrationResource_maxPerSecondMember1 property value. Composed type representation for type {@link IntegrationResourceMaxPerSecondMember1}
         * @param value Value to set for the IntegrationResource_maxPerSecondMember1 property.
         */
        public void setIntegrationResourceMaxPerSecondMember1(@jakarta.annotation.Nullable final IntegrationResourceMaxPerSecondMember1 value) {
            this.backingStore.set("integrationResourceMaxPerSecondMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link IntegrationResourcePresetMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class IntegrationResourcePreset implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link IntegrationResourcePreset} and sets the default values.
         */
        public IntegrationResourcePreset() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link IntegrationResourcePreset}
         */
        @jakarta.annotation.Nonnull
        public static IntegrationResourcePreset createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final IntegrationResourcePreset result = new IntegrationResourcePreset();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setIntegrationResourcePresetMember1(new IntegrationResourcePresetMember1());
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
            if (this.getIntegrationResourcePresetMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getIntegrationResourcePresetMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the IntegrationResource_presetMember1 property value. Composed type representation for type {@link IntegrationResourcePresetMember1}
         * @return a {@link IntegrationResourcePresetMember1}
         */
        @jakarta.annotation.Nullable
        public IntegrationResourcePresetMember1 getIntegrationResourcePresetMember1() {
            return this.backingStore.get("integrationResourcePresetMember1");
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
                writer.writeObjectValue(null, this.getIntegrationResourcePresetMember1());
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
         * Sets the IntegrationResource_presetMember1 property value. Composed type representation for type {@link IntegrationResourcePresetMember1}
         * @param value Value to set for the IntegrationResource_presetMember1 property.
         */
        public void setIntegrationResourcePresetMember1(@jakarta.annotation.Nullable final IntegrationResourcePresetMember1 value) {
            this.backingStore.set("integrationResourcePresetMember1", value);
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
