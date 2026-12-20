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
 * The first sender of a new account: a sender whose Connection is the account the request creates.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConnectionFirstSenderInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ConnectionFirstSenderInput} and sets the default values.
     */
    public ConnectionFirstSenderInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ConnectionFirstSenderInput}
     */
    @jakarta.annotation.Nonnull
    public static ConnectionFirstSenderInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ConnectionFirstSenderInput();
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
     * Gets the config property value. A sender whose Connection is the one being created with it.
     * @return a {@link ConnectionFirstSenderConfigInput}
     */
    @jakarta.annotation.Nullable
    public ConnectionFirstSenderConfigInput getConfig() {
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("config", (n) -> { this.setConfig(n.getObjectValue(ConnectionFirstSenderConfigInput::createFromDiscriminatorValue)); });
        deserializerMap.put("enabled", (n) -> { this.setEnabled(n.getBooleanValue()); });
        deserializerMap.put("isDefault", (n) -> { this.setIsDefault(n.getBooleanValue()); });
        deserializerMap.put("maxPerDay", (n) -> { this.setMaxPerDay(n.getObjectValue(MaxPerDay::createFromDiscriminatorValue)); });
        deserializerMap.put("maxPerSecond", (n) -> { this.setMaxPerSecond(n.getObjectValue(MaxPerSecond::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the isDefault property value. Whether it becomes its Channel&apos;s default. The first Integration of a Channel is its default whatever this says, except a Built-in provider&apos;s sender such as the Test inbox
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getIsDefault() {
        return this.backingStore.get("isDefault");
    }
    /**
     * Gets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit
     * @return a {@link MaxPerDay}
     */
    @jakarta.annotation.Nullable
    public MaxPerDay getMaxPerDay() {
        return this.backingStore.get("maxPerDay");
    }
    /**
     * Gets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); omit or null for no limit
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
     * Sets the config property value. A sender whose Connection is the one being created with it.
     * @param value Value to set for the config property.
     */
    public void setConfig(@jakarta.annotation.Nullable final ConnectionFirstSenderConfigInput value) {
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
     * Sets the isDefault property value. Whether it becomes its Channel&apos;s default. The first Integration of a Channel is its default whatever this says, except a Built-in provider&apos;s sender such as the Test inbox
     * @param value Value to set for the isDefault property.
     */
    public void setIsDefault(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("isDefault", value);
    }
    /**
     * Sets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit
     * @param value Value to set for the maxPerDay property.
     */
    public void setMaxPerDay(@jakarta.annotation.Nullable final MaxPerDay value) {
        this.backingStore.set("maxPerDay", value);
    }
    /**
     * Sets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); omit or null for no limit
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
}
