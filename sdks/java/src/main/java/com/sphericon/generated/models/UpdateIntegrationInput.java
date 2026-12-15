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
 * Update an Integration. Omit `config` to keep stored credentials; blank secret fields inside it keep the stored secret.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UpdateIntegrationInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link UpdateIntegrationInput} and sets the default values.
     */
    public UpdateIntegrationInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link UpdateIntegrationInput}
     */
    @jakarta.annotation.Nonnull
    public static UpdateIntegrationInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new UpdateIntegrationInput();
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
        deserializerMap.put("inbound", (n) -> { this.setInbound(n.getObjectValue(InboundInput::createFromDiscriminatorValue)); });
        deserializerMap.put("isDefault", (n) -> { this.setIsDefault(n.getBooleanValue()); });
        deserializerMap.put("maxPerDay", (n) -> { this.setMaxPerDay(n.getObjectValue(MaxPerDay::createFromDiscriminatorValue)); });
        deserializerMap.put("maxPerSecond", (n) -> { this.setMaxPerSecond(n.getObjectValue(MaxPerSecond::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("retireSecrets", (n) -> { this.setRetireSecrets(n.getBooleanValue()); });
        return deserializerMap;
    }
    /**
     * Gets the inbound property value. The Inbound adapter to read provider callbacks with; null removes it, omit to keep. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it
     * @return a {@link InboundInput}
     */
    @jakarta.annotation.Nullable
    public InboundInput getInbound() {
        return this.backingStore.get("inbound");
    }
    /**
     * Gets the isDefault property value. The isDefault property
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getIsDefault() {
        return this.backingStore.get("isDefault");
    }
    /**
     * Gets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); null clears the limit, omit to keep. An SES-compatible service (`sesCompatible`) cannot be left without it
     * @return a {@link MaxPerDay}
     */
    @jakarta.annotation.Nullable
    public MaxPerDay getMaxPerDay() {
        return this.backingStore.get("maxPerDay");
    }
    /**
     * Gets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); null clears the limit, omit to keep. An SES-compatible service (`sesCompatible`) cannot be left without it
     * @return a {@link MaxPerSecond}
     */
    @jakarta.annotation.Nullable
    public MaxPerSecond getMaxPerSecond() {
        return this.backingStore.get("maxPerSecond");
    }
    /**
     * Gets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the retireSecrets property value. Stop accepting the retiring value of every rotating secret
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getRetireSecrets() {
        return this.backingStore.get("retireSecrets");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("config", this.getConfig());
        writer.writeBooleanValue("enabled", this.getEnabled());
        writer.writeObjectValue("inbound", this.getInbound());
        writer.writeBooleanValue("isDefault", this.getIsDefault());
        writer.writeObjectValue("maxPerDay", this.getMaxPerDay());
        writer.writeObjectValue("maxPerSecond", this.getMaxPerSecond());
        writer.writeStringValue("name", this.getName());
        writer.writeBooleanValue("retireSecrets", this.getRetireSecrets());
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
     * Sets the inbound property value. The Inbound adapter to read provider callbacks with; null removes it, omit to keep. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it
     * @param value Value to set for the inbound property.
     */
    public void setInbound(@jakarta.annotation.Nullable final InboundInput value) {
        this.backingStore.set("inbound", value);
    }
    /**
     * Sets the isDefault property value. The isDefault property
     * @param value Value to set for the isDefault property.
     */
    public void setIsDefault(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("isDefault", value);
    }
    /**
     * Sets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); null clears the limit, omit to keep. An SES-compatible service (`sesCompatible`) cannot be left without it
     * @param value Value to set for the maxPerDay property.
     */
    public void setMaxPerDay(@jakarta.annotation.Nullable final MaxPerDay value) {
        this.backingStore.set("maxPerDay", value);
    }
    /**
     * Sets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); null clears the limit, omit to keep. An SES-compatible service (`sesCompatible`) cannot be left without it
     * @param value Value to set for the maxPerSecond property.
     */
    public void setMaxPerSecond(@jakarta.annotation.Nullable final MaxPerSecond value) {
        this.backingStore.set("maxPerSecond", value);
    }
    /**
     * Sets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the retireSecrets property value. Stop accepting the retiring value of every rotating secret
     * @param value Value to set for the retireSecrets property.
     */
    public void setRetireSecrets(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("retireSecrets", value);
    }
}
