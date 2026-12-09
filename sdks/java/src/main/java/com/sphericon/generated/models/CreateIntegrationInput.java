package com.sphericon.generated.models;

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
 * Create an Integration. The provider and channel are derived from `config.kind`. A Test inbox (`inbox`) takes no credentials, never becomes the default by itself, and a second one is refused with 409. A Telegram bot (`telegram`) is checked with Telegram and its webhook set before the save; a refusal is a 422. A Twilio account (`twilio`) is checked with Twilio and its sender&apos;s callbacks set before the save; a refusal is a 422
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
     * Gets the config property value. Provider config submitted by the caller, discriminated by `kind`.
     * @return a {@link IntegrationConfigInput}
     */
    @jakarta.annotation.Nullable
    public IntegrationConfigInput getConfig() {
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
        deserializerMap.put("config", (n) -> { this.setConfig(n.getObjectValue(IntegrationConfigInput::createFromDiscriminatorValue)); });
        deserializerMap.put("enabled", (n) -> { this.setEnabled(n.getBooleanValue()); });
        deserializerMap.put("isDefault", (n) -> { this.setIsDefault(n.getBooleanValue()); });
        deserializerMap.put("maxPerDay", (n) -> { this.setMaxPerDay(n.getIntegerValue()); });
        deserializerMap.put("maxPerSecond", (n) -> { this.setMaxPerSecond(n.getIntegerValue()); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("params", (n) -> { this.setParams(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("preset", (n) -> { this.setPreset(n.getStringValue()); });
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
     * Gets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES Integration with an `endpoint`, which requires it
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getMaxPerDay() {
        return this.backingStore.get("maxPerDay");
    }
    /**
     * Gets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES Integration with an `endpoint`, which requires it
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getMaxPerSecond() {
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
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPreset() {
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
        writer.writeIntegerValue("maxPerDay", this.getMaxPerDay());
        writer.writeIntegerValue("maxPerSecond", this.getMaxPerSecond());
        writer.writeStringValue("name", this.getName());
        writer.writeObjectValue("params", this.getParams());
        writer.writeStringValue("preset", this.getPreset());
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
     * Sets the config property value. Provider config submitted by the caller, discriminated by `kind`.
     * @param value Value to set for the config property.
     */
    public void setConfig(@jakarta.annotation.Nullable final IntegrationConfigInput value) {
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
     * Sets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES Integration with an `endpoint`, which requires it
     * @param value Value to set for the maxPerDay property.
     */
    public void setMaxPerDay(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("maxPerDay", value);
    }
    /**
     * Sets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES Integration with an `endpoint`, which requires it
     * @param value Value to set for the maxPerSecond property.
     */
    public void setMaxPerSecond(@jakarta.annotation.Nullable final Integer value) {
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
    public void setPreset(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("preset", value);
    }
}
