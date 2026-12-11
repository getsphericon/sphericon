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
 * Create an Integration. The provider and channel are derived from `config.kind`. A Test inbox (`inbox`) takes no credentials, never becomes the default by itself, and a second one is refused with 409. A Telegram bot (`telegram`) is checked with Telegram and its webhook set before the save; a refusal is a 400. A Twilio account (`twilioApiKey` or `twilioAuthToken`) is checked with Twilio and its sender&apos;s callbacks set before the save; a refusal is a 400
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateIntegrationInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateIntegrationInput} and sets the default values.
     */
    public CreateIntegrationInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateIntegrationInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateIntegrationInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateIntegrationInput();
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
     * Gets the config property value. Provider config as a create writes it, discriminated by `kind`: what an update takes, with the secrets a create has no stored one of required (ADR 0234)
     * @return a {@link CreateIntegrationConfigInput}
     */
    @jakarta.annotation.Nullable
    public CreateIntegrationConfigInput getConfig() {
        return this.backingStore.get("config");
    }
    /**
     * Gets the enabled property value. The enabled property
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("config", (n) -> { this.setConfig(n.getObjectValue(CreateIntegrationConfigInput::createFromDiscriminatorValue)); });
        deserializerMap.put("enabled", (n) -> { this.setEnabled(n.getBooleanValue()); });
        deserializerMap.put("isDefault", (n) -> { this.setIsDefault(n.getBooleanValue()); });
        deserializerMap.put("maxPerDay", (n) -> { this.setMaxPerDay(n.getObjectValue(MaxPerDay::createFromDiscriminatorValue)); });
        deserializerMap.put("maxPerSecond", (n) -> { this.setMaxPerSecond(n.getObjectValue(MaxPerSecond::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("params", (n) -> { this.setParams(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("preset", (n) -> { this.setPreset(n.getObjectValue(CreateIntegrationInputPreset::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the isDefault property value. Whether it becomes its Channel&apos;s default. The first Integration of a Channel is its default whatever this says, except a Test inbox
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getIsDefault() {
        return this.backingStore.get("isDefault");
    }
    /**
     * Gets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
     * @return a {@link MaxPerDay}
     */
    @jakarta.annotation.Nullable
    public MaxPerDay getMaxPerDay() {
        return this.backingStore.get("maxPerDay");
    }
    /**
     * Gets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
     * @return a {@link MaxPerSecond}
     */
    @jakarta.annotation.Nullable
    public MaxPerSecond getMaxPerSecond() {
        return this.backingStore.get("maxPerSecond");
    }
    /**
     * Gets the name property value. Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the params property value. The Preset&apos;s params, validated against its `paramsSchema`: read the schema first. A Telegram integration takes none; a Twilio integration takes the `twilio` Preset&apos;s `auth_token`, required beside an API key; one that sends with its Auth Token has its callbacks signed with that token when it is left out
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getParams() {
        return this.backingStore.get("params");
    }
    /**
     * Gets the preset property value. Name of a Preset from `presets_list` to read provider callbacks (bounces, complaints) with. A Telegram integration takes none: it always reads its bot&apos;s updates with the built-in `telegram` Preset. A Twilio integration always reads its callbacks with the built-in `twilio` Preset, which no other integration takes
     * @return a {@link CreateIntegrationInputPreset}
     */
    @jakarta.annotation.Nullable
    public CreateIntegrationInputPreset getPreset() {
        return this.backingStore.get("preset");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("config", this.getConfig());
        writer.writeBooleanValue("enabled", this.getEnabled());
        writer.writeBooleanValue("isDefault", this.getIsDefault());
        writer.writeObjectValue("maxPerDay", this.getMaxPerDay());
        writer.writeObjectValue("maxPerSecond", this.getMaxPerSecond());
        writer.writeStringValue("name", this.getName());
        writer.writeObjectValue("params", this.getParams());
        writer.writeObjectValue("preset", this.getPreset());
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
     * Sets the config property value. Provider config as a create writes it, discriminated by `kind`: what an update takes, with the secrets a create has no stored one of required (ADR 0234)
     * @param value Value to set for the config property.
     */
    public void setConfig(@jakarta.annotation.Nullable final CreateIntegrationConfigInput value) {
        this.backingStore.set("config", value);
    }
    /**
     * Sets the enabled property value. The enabled property
     * @param value Value to set for the enabled property.
     */
    public void setEnabled(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("enabled", value);
    }
    /**
     * Sets the isDefault property value. Whether it becomes its Channel&apos;s default. The first Integration of a Channel is its default whatever this says, except a Test inbox
     * @param value Value to set for the isDefault property.
     */
    public void setIsDefault(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("isDefault", value);
    }
    /**
     * Sets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
     * @param value Value to set for the maxPerDay property.
     */
    public void setMaxPerDay(@jakarta.annotation.Nullable final MaxPerDay value) {
        this.backingStore.set("maxPerDay", value);
    }
    /**
     * Sets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
     * @param value Value to set for the maxPerSecond property.
     */
    public void setMaxPerSecond(@jakarta.annotation.Nullable final MaxPerSecond value) {
        this.backingStore.set("maxPerSecond", value);
    }
    /**
     * Sets the name property value. Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the params property value. The Preset&apos;s params, validated against its `paramsSchema`: read the schema first. A Telegram integration takes none; a Twilio integration takes the `twilio` Preset&apos;s `auth_token`, required beside an API key; one that sends with its Auth Token has its callbacks signed with that token when it is left out
     * @param value Value to set for the params property.
     */
    public void setParams(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("params", value);
    }
    /**
     * Sets the preset property value. Name of a Preset from `presets_list` to read provider callbacks (bounces, complaints) with. A Telegram integration takes none: it always reads its bot&apos;s updates with the built-in `telegram` Preset. A Twilio integration always reads its callbacks with the built-in `twilio` Preset, which no other integration takes
     * @param value Value to set for the preset property.
     */
    public void setPreset(@jakarta.annotation.Nullable final CreateIntegrationInputPreset value) {
        this.backingStore.set("preset", value);
    }
    /**
     * Composed type wrapper for classes {@link CreateIntegrationInputPresetMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CreateIntegrationInputPreset implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CreateIntegrationInputPreset} and sets the default values.
         */
        public CreateIntegrationInputPreset() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CreateIntegrationInputPreset}
         */
        @jakarta.annotation.Nonnull
        public static CreateIntegrationInputPreset createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CreateIntegrationInputPreset result = new CreateIntegrationInputPreset();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCreateIntegrationInputPresetMember1(new CreateIntegrationInputPresetMember1());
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
         * Gets the CreateIntegrationInput_presetMember1 property value. Composed type representation for type {@link CreateIntegrationInputPresetMember1}
         * @return a {@link CreateIntegrationInputPresetMember1}
         */
        @jakarta.annotation.Nullable
        public CreateIntegrationInputPresetMember1 getCreateIntegrationInputPresetMember1() {
            return this.backingStore.get("createIntegrationInputPresetMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCreateIntegrationInputPresetMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCreateIntegrationInputPresetMember1());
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
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getCreateIntegrationInputPresetMember1());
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
         * Sets the CreateIntegrationInput_presetMember1 property value. Composed type representation for type {@link CreateIntegrationInputPresetMember1}
         * @param value Value to set for the CreateIntegrationInput_presetMember1 property.
         */
        public void setCreateIntegrationInputPresetMember1(@jakarta.annotation.Nullable final CreateIntegrationInputPresetMember1 value) {
            this.backingStore.set("createIntegrationInputPresetMember1", value);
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
