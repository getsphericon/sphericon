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
 * SES credentials
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SesConfigInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SesConfigInput} and sets the default values.
     */
    public SesConfigInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SesConfigInput}
     */
    @jakarta.annotation.Nonnull
    public static SesConfigInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SesConfigInput();
    }
    /**
     * Gets the accessKeyId property value. The accessKeyId property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAccessKeyId() {
        return this.backingStore.get("accessKeyId");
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
     * Gets the configurationSet property value. The SES configuration set every send through the Integration names, to route it to a dedicated IP pool. Omit or null to send through the account&apos;s default pool; an update that omits it clears it. Saving asks SES whether the set exists, best effort: an unknown set saves with `configurationSetMissing` and is never refused
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getConfigurationSet() {
        return this.backingStore.get("configurationSet");
    }
    /**
     * Gets the endpoint property value. Custom SES-compatible API endpoint (e.g. Yandex Cloud Postbox); empty for AWS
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
        deserializerMap.put("accessKeyId", (n) -> { this.setAccessKeyId(n.getStringValue()); });
        deserializerMap.put("configurationSet", (n) -> { this.setConfigurationSet(n.getStringValue()); });
        deserializerMap.put("endpoint", (n) -> { this.setEndpoint(n.getStringValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("fromName", (n) -> { this.setFromName(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(SesConfigInputKind::forValue)); });
        deserializerMap.put("region", (n) -> { this.setRegion(n.getStringValue()); });
        deserializerMap.put("secretAccessKey", (n) -> { this.setSecretAccessKey(n.getStringValue()); });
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
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFromName() {
        return this.backingStore.get("fromName");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link SesConfigInputKind}
     */
    @jakarta.annotation.Nullable
    public SesConfigInputKind getKind() {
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
     * Gets the secretAccessKey property value. The secretAccessKey property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSecretAccessKey() {
        return this.backingStore.get("secretAccessKey");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("accessKeyId", this.getAccessKeyId());
        writer.writeStringValue("configurationSet", this.getConfigurationSet());
        writer.writeStringValue("endpoint", this.getEndpoint());
        writer.writeStringValue("from", this.getFrom());
        writer.writeStringValue("fromName", this.getFromName());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("region", this.getRegion());
        writer.writeStringValue("secretAccessKey", this.getSecretAccessKey());
    }
    /**
     * Sets the accessKeyId property value. The accessKeyId property
     * @param value Value to set for the accessKeyId property.
     */
    public void setAccessKeyId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("accessKeyId", value);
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
     * Sets the configurationSet property value. The SES configuration set every send through the Integration names, to route it to a dedicated IP pool. Omit or null to send through the account&apos;s default pool; an update that omits it clears it. Saving asks SES whether the set exists, best effort: an unknown set saves with `configurationSetMissing` and is never refused
     * @param value Value to set for the configurationSet property.
     */
    public void setConfigurationSet(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("configurationSet", value);
    }
    /**
     * Sets the endpoint property value. Custom SES-compatible API endpoint (e.g. Yandex Cloud Postbox); empty for AWS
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
    public void setFromName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("fromName", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final SesConfigInputKind value) {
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
     * Sets the secretAccessKey property value. The secretAccessKey property
     * @param value Value to set for the secretAccessKey property.
     */
    public void setSecretAccessKey(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("secretAccessKey", value);
    }
}
