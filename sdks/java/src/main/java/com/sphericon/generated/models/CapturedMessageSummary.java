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
 * A Captured message as the list shows it: without the content
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CapturedMessageSummary implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CapturedMessageSummary} and sets the default values.
     */
    public CapturedMessageSummary() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CapturedMessageSummary}
     */
    @jakarta.annotation.Nonnull
    public static CapturedMessageSummary createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CapturedMessageSummary();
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
     * Gets the createdAt property value. When the message was captured
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(11);
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("fromName", (n) -> { this.setFromName(n.getStringValue()); });
        deserializerMap.put("fromUnverified", (n) -> { this.setFromUnverified(n.getBooleanValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getStringValue()); });
        deserializerMap.put("outboundMessageId", (n) -> { this.setOutboundMessageId(n.getStringValue()); });
        deserializerMap.put("recipient", (n) -> { this.setRecipient(n.getStringValue()); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getObjectValue(CapturedMessageSummarySendingSource::createFromDiscriminatorValue)); });
        deserializerMap.put("subject", (n) -> { this.setSubject(n.getStringValue()); });
        deserializerMap.put("surface", (n) -> { this.setSurface(n.getEnumValue(CapturedMessageSurface::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the from property value. The From address as it was, not rewritten
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFrom() {
        return this.backingStore.get("from");
    }
    /**
     * Gets the fromName property value. The From name; null when the message has none
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFromName() {
        return this.backingStore.get("fromName");
    }
    /**
     * Gets the fromUnverified property value. True when the From is not on a verified Sending domain: the message would not pass the Sending-domain gate at a provider that delivers outside
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getFromUnverified() {
        return this.backingStore.get("fromUnverified");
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
     * Gets the integrationId property value. The Test inbox (Integration) that captured the message
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getIntegrationId() {
        return this.backingStore.get("integrationId");
    }
    /**
     * Gets the outboundMessageId property value. The Outbound message of the send; null for a Test send, which records none
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getOutboundMessageId() {
        return this.backingStore.get("outboundMessageId");
    }
    /**
     * Gets the recipient property value. Normalized (lower-cased) recipient address
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getRecipient() {
        return this.backingStore.get("recipient");
    }
    /**
     * Gets the sendingSource property value. The Sending source of a Broadcast or Automation send; null for a Transactional or Test send
     * @return a {@link CapturedMessageSummarySendingSource}
     */
    @jakarta.annotation.Nullable
    public CapturedMessageSummarySendingSource getSendingSource() {
        return this.backingStore.get("sendingSource");
    }
    /**
     * Gets the subject property value. The subject
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSubject() {
        return this.backingStore.get("subject");
    }
    /**
     * Gets the surface property value. The surface that asked for the send
     * @return a {@link CapturedMessageSurface}
     */
    @jakarta.annotation.Nullable
    public CapturedMessageSurface getSurface() {
        return this.backingStore.get("surface");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeStringValue("from", this.getFrom());
        writer.writeStringValue("fromName", this.getFromName());
        writer.writeBooleanValue("fromUnverified", this.getFromUnverified());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("integrationId", this.getIntegrationId());
        writer.writeStringValue("outboundMessageId", this.getOutboundMessageId());
        writer.writeStringValue("recipient", this.getRecipient());
        writer.writeObjectValue("sendingSource", this.getSendingSource());
        writer.writeStringValue("subject", this.getSubject());
        writer.writeEnumValue("surface", this.getSurface());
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
     * Sets the createdAt property value. When the message was captured
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the from property value. The From address as it was, not rewritten
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the fromName property value. The From name; null when the message has none
     * @param value Value to set for the fromName property.
     */
    public void setFromName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("fromName", value);
    }
    /**
     * Sets the fromUnverified property value. True when the From is not on a verified Sending domain: the message would not pass the Sending-domain gate at a provider that delivers outside
     * @param value Value to set for the fromUnverified property.
     */
    public void setFromUnverified(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("fromUnverified", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the integrationId property value. The Test inbox (Integration) that captured the message
     * @param value Value to set for the integrationId property.
     */
    public void setIntegrationId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("integrationId", value);
    }
    /**
     * Sets the outboundMessageId property value. The Outbound message of the send; null for a Test send, which records none
     * @param value Value to set for the outboundMessageId property.
     */
    public void setOutboundMessageId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("outboundMessageId", value);
    }
    /**
     * Sets the recipient property value. Normalized (lower-cased) recipient address
     * @param value Value to set for the recipient property.
     */
    public void setRecipient(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("recipient", value);
    }
    /**
     * Sets the sendingSource property value. The Sending source of a Broadcast or Automation send; null for a Transactional or Test send
     * @param value Value to set for the sendingSource property.
     */
    public void setSendingSource(@jakarta.annotation.Nullable final CapturedMessageSummarySendingSource value) {
        this.backingStore.set("sendingSource", value);
    }
    /**
     * Sets the subject property value. The subject
     * @param value Value to set for the subject property.
     */
    public void setSubject(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subject", value);
    }
    /**
     * Sets the surface property value. The surface that asked for the send
     * @param value Value to set for the surface property.
     */
    public void setSurface(@jakarta.annotation.Nullable final CapturedMessageSurface value) {
        this.backingStore.set("surface", value);
    }
}
