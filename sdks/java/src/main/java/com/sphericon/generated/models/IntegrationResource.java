package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * A Sending integration. Provider authorization for a connected sender is managed on its Connection.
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
     * Gets the connectionHold property value. Why the Connection this sender sends through holds it (ADR 0327): `provider_stopped` or `provider_refused`, the Connection&apos;s standing, which holds every sender through it; or `no_connection` for a sender of a Provider that is not a Built-in provider and has no Connection (ADR 0327); null when nothing holds it.
     * @return a {@link HoldReason}
     */
    @jakarta.annotation.Nullable
    public HoldReason getConnectionHold() {
        return this.backingStore.get("connectionHold");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(16);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(IntegrationChannel::forValue)); });
        deserializerMap.put("config", (n) -> { this.setConfig(n.getObjectValue(IntegrationConfig::createFromDiscriminatorValue)); });
        deserializerMap.put("connectionHold", (n) -> { this.setConnectionHold(n.getEnumValue(HoldReason::forValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("discardedAt", (n) -> { this.setDiscardedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("enabled", (n) -> { this.setEnabled(n.getBooleanValue()); });
        deserializerMap.put("hookUrl", (n) -> { this.setHookUrl(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("inbound", (n) -> { this.setInbound(n.getObjectValue(InboundResource::createFromDiscriminatorValue)); });
        deserializerMap.put("inboundAdapters", (n) -> { this.setInboundAdapters(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("isDefault", (n) -> { this.setIsDefault(n.getBooleanValue()); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("provider", (n) -> { this.setProvider(n.getStringValue()); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("warnings", (n) -> { this.setWarnings(n.getCollectionOfObjectValues(SenderWarning::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the hookUrl property value. Where the provider posts this Integration&apos;s callbacks: paste it into the provider. The key in it is an address, not the authentication (the adapter&apos;s signature or secret is)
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
     * Gets the inbound property value. The Inbound adapter this Integration&apos;s provider callbacks are read with, with its settings (secrets are never returned); null when it names none
     * @return a {@link InboundResource}
     */
    @jakarta.annotation.Nullable
    public InboundResource getInbound() {
        return this.backingStore.get("inbound");
    }
    /**
     * Gets the inboundAdapters property value. The names of the Inbound adapters this Integration&apos;s provider lets a caller choose among, as its Provider&apos;s manifest lists them: empty where its adapter is fixed by the Provider or it takes none (the Test inbox)
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getInboundAdapters() {
        return this.backingStore.get("inboundAdapters");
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
     * Gets the name property value. Human-readable label
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the provider property value. Concrete provider
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getProvider() {
        return this.backingStore.get("provider");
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
     * Gets the updatedAt property value. Last update timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getUpdatedAt() {
        return this.backingStore.get("updatedAt");
    }
    /**
     * Gets the warnings property value. What is wrong with this sender&apos;s settings, by code and property; the caller words it. Empty when nothing is.
     * @return a {@link java.util.List<SenderWarning>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<SenderWarning> getWarnings() {
        return this.backingStore.get("warnings");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("config", this.getConfig());
        writer.writeEnumValue("connectionHold", this.getConnectionHold());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("discardedAt", this.getDiscardedAt());
        writer.writeBooleanValue("enabled", this.getEnabled());
        writer.writeStringValue("hookUrl", this.getHookUrl());
        writer.writeStringValue("id", this.getId());
        writer.writeObjectValue("inbound", this.getInbound());
        writer.writeCollectionOfPrimitiveValues("inboundAdapters", this.getInboundAdapters());
        writer.writeBooleanValue("isDefault", this.getIsDefault());
        writer.writeStringValue("name", this.getName());
        writer.writeStringValue("provider", this.getProvider());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeOffsetDateTimeValue("updatedAt", this.getUpdatedAt());
        writer.writeCollectionOfObjectValues("warnings", this.getWarnings());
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
     * Sets the connectionHold property value. Why the Connection this sender sends through holds it (ADR 0327): `provider_stopped` or `provider_refused`, the Connection&apos;s standing, which holds every sender through it; or `no_connection` for a sender of a Provider that is not a Built-in provider and has no Connection (ADR 0327); null when nothing holds it.
     * @param value Value to set for the connectionHold property.
     */
    public void setConnectionHold(@jakarta.annotation.Nullable final HoldReason value) {
        this.backingStore.set("connectionHold", value);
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
     * Sets the hookUrl property value. Where the provider posts this Integration&apos;s callbacks: paste it into the provider. The key in it is an address, not the authentication (the adapter&apos;s signature or secret is)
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
     * Sets the inbound property value. The Inbound adapter this Integration&apos;s provider callbacks are read with, with its settings (secrets are never returned); null when it names none
     * @param value Value to set for the inbound property.
     */
    public void setInbound(@jakarta.annotation.Nullable final InboundResource value) {
        this.backingStore.set("inbound", value);
    }
    /**
     * Sets the inboundAdapters property value. The names of the Inbound adapters this Integration&apos;s provider lets a caller choose among, as its Provider&apos;s manifest lists them: empty where its adapter is fixed by the Provider or it takes none (the Test inbox)
     * @param value Value to set for the inboundAdapters property.
     */
    public void setInboundAdapters(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("inboundAdapters", value);
    }
    /**
     * Sets the isDefault property value. Whether this is the default provider for its channel
     * @param value Value to set for the isDefault property.
     */
    public void setIsDefault(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("isDefault", value);
    }
    /**
     * Sets the name property value. Human-readable label
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the provider property value. Concrete provider
     * @param value Value to set for the provider property.
     */
    public void setProvider(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("provider", value);
    }
    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer&apos;s `ETag`: an update names it in `If-Match`. A provider&apos;s reading of the integration (its quota, standing and refusal) does not move it
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
    /**
     * Sets the warnings property value. What is wrong with this sender&apos;s settings, by code and property; the caller words it. Empty when nothing is.
     * @param value Value to set for the warnings property.
     */
    public void setWarnings(@jakarta.annotation.Nullable final java.util.List<SenderWarning> value) {
        this.backingStore.set("warnings", value);
    }
}
