package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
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
 * The settings and callback setup outcome for a Connection-backed SMS sender.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConnectedSmsConfig implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ConnectedSmsConfig} and sets the default values.
     */
    public ConnectedSmsConfig() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ConnectedSmsConfig}
     */
    @jakarta.annotation.Nonnull
    public static ConnectedSmsConfig createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ConnectedSmsConfig();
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
     * Gets the callbackSetup property value. How an SMS sender&apos;s callbacks reach the Integration&apos;s hook (ADR 0308).
     * @return a {@link CallbackSetup}
     */
    @jakarta.annotation.Nullable
    public CallbackSetup getCallbackSetup() {
        return this.backingStore.get("callbackSetup");
    }
    /**
     * Gets the connectionId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getConnectionId() {
        return this.backingStore.get("connectionId");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("callbackSetup", (n) -> { this.setCallbackSetup(n.getEnumValue(CallbackSetup::forValue)); });
        deserializerMap.put("connectionId", (n) -> { this.setConnectionId(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(ConnectedSmsConfigKind::forValue)); });
        deserializerMap.put("settings", (n) -> { this.setSettings(n.getObjectValue(SmsSenderSettings::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link ConnectedSmsConfigKind}
     */
    @jakarta.annotation.Nullable
    public ConnectedSmsConfigKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the settings property value. An SMS sender&apos;s settings: the object the Provider&apos;s SMS use schema describes (`from` and the fields it depends on).
     * @return a {@link SmsSenderSettings}
     */
    @jakarta.annotation.Nullable
    public SmsSenderSettings getSettings() {
        return this.backingStore.get("settings");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("callbackSetup", this.getCallbackSetup());
        writer.writeStringValue("connectionId", this.getConnectionId());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("settings", this.getSettings());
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
     * Sets the callbackSetup property value. How an SMS sender&apos;s callbacks reach the Integration&apos;s hook (ADR 0308).
     * @param value Value to set for the callbackSetup property.
     */
    public void setCallbackSetup(@jakarta.annotation.Nullable final CallbackSetup value) {
        this.backingStore.set("callbackSetup", value);
    }
    /**
     * Sets the connectionId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the connectionId property.
     */
    public void setConnectionId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("connectionId", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final ConnectedSmsConfigKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the settings property value. An SMS sender&apos;s settings: the object the Provider&apos;s SMS use schema describes (`from` and the fields it depends on).
     * @param value Value to set for the settings property.
     */
    public void setSettings(@jakarta.annotation.Nullable final SmsSenderSettings value) {
        this.backingStore.set("settings", value);
    }
}
