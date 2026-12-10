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
 * A message a Test inbox kept instead of sending it out: what the recipient would have received
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CapturedMessageResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CapturedMessageResource} and sets the default values.
     */
    public CapturedMessageResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CapturedMessageResource}
     */
    @jakarta.annotation.Nonnull
    public static CapturedMessageResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CapturedMessageResource();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(15);
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("fromName", (n) -> { this.setFromName(n.getObjectValue(CapturedMessageResourceFromName::createFromDiscriminatorValue)); });
        deserializerMap.put("fromUnverified", (n) -> { this.setFromUnverified(n.getBooleanValue()); });
        deserializerMap.put("headers", (n) -> { this.setHeaders(n.getCollectionOfObjectValues(CapturedMessageHeader::createFromDiscriminatorValue)); });
        deserializerMap.put("html", (n) -> { this.setHtml(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getStringValue()); });
        deserializerMap.put("links", (n) -> { this.setLinks(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("outboundMessageId", (n) -> { this.setOutboundMessageId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("recipient", (n) -> { this.setRecipient(n.getStringValue()); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getObjectValue(SendingSource::createFromDiscriminatorValue)); });
        deserializerMap.put("subject", (n) -> { this.setSubject(n.getStringValue()); });
        deserializerMap.put("surface", (n) -> { this.setSurface(n.getEnumValue(CapturedMessageSurface::forValue)); });
        deserializerMap.put("text", (n) -> { this.setText(n.getStringValue()); });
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
     * @return a {@link CapturedMessageResourceFromName}
     */
    @jakarta.annotation.Nullable
    public CapturedMessageResourceFromName getFromName() {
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
     * Gets the headers property value. The header lines the message would carry on the wire, in order
     * @return a {@link java.util.List<CapturedMessageHeader>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<CapturedMessageHeader> getHeaders() {
        return this.backingStore.get("headers");
    }
    /**
     * Gets the html property value. The HTML part
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getHtml() {
        return this.backingStore.get("html");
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
     * Gets the links property value. The URLs of the links of the HTML part, tracker links as the recipient would get them
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getLinks() {
        return this.backingStore.get("links");
    }
    /**
     * Gets the outboundMessageId property value. The Outbound message of the send; null for a Test send, which records none
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getOutboundMessageId() {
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
     * @return a {@link SendingSource}
     */
    @jakarta.annotation.Nullable
    public SendingSource getSendingSource() {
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
     * Gets the text property value. The text part
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getText() {
        return this.backingStore.get("text");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeStringValue("from", this.getFrom());
        writer.writeObjectValue("fromName", this.getFromName());
        writer.writeBooleanValue("fromUnverified", this.getFromUnverified());
        writer.writeCollectionOfObjectValues("headers", this.getHeaders());
        writer.writeStringValue("html", this.getHtml());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("integrationId", this.getIntegrationId());
        writer.writeCollectionOfPrimitiveValues("links", this.getLinks());
        writer.writeObjectValue("outboundMessageId", this.getOutboundMessageId());
        writer.writeStringValue("recipient", this.getRecipient());
        writer.writeObjectValue("sendingSource", this.getSendingSource());
        writer.writeStringValue("subject", this.getSubject());
        writer.writeEnumValue("surface", this.getSurface());
        writer.writeStringValue("text", this.getText());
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
    public void setFromName(@jakarta.annotation.Nullable final CapturedMessageResourceFromName value) {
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
     * Sets the headers property value. The header lines the message would carry on the wire, in order
     * @param value Value to set for the headers property.
     */
    public void setHeaders(@jakarta.annotation.Nullable final java.util.List<CapturedMessageHeader> value) {
        this.backingStore.set("headers", value);
    }
    /**
     * Sets the html property value. The HTML part
     * @param value Value to set for the html property.
     */
    public void setHtml(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("html", value);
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
     * Sets the links property value. The URLs of the links of the HTML part, tracker links as the recipient would get them
     * @param value Value to set for the links property.
     */
    public void setLinks(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("links", value);
    }
    /**
     * Sets the outboundMessageId property value. The Outbound message of the send; null for a Test send, which records none
     * @param value Value to set for the outboundMessageId property.
     */
    public void setOutboundMessageId(@jakarta.annotation.Nullable final EntityId value) {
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
    public void setSendingSource(@jakarta.annotation.Nullable final SendingSource value) {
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
    /**
     * Sets the text property value. The text part
     * @param value Value to set for the text property.
     */
    public void setText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("text", value);
    }
    /**
     * Composed type wrapper for classes {@link CapturedMessageResourceFromNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CapturedMessageResourceFromName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CapturedMessageResourceFromName} and sets the default values.
         */
        public CapturedMessageResourceFromName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CapturedMessageResourceFromName}
         */
        @jakarta.annotation.Nonnull
        public static CapturedMessageResourceFromName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CapturedMessageResourceFromName result = new CapturedMessageResourceFromName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCapturedMessageResourceFromNameMember1(new CapturedMessageResourceFromNameMember1());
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
         * Gets the CapturedMessageResource_fromNameMember1 property value. Composed type representation for type {@link CapturedMessageResourceFromNameMember1}
         * @return a {@link CapturedMessageResourceFromNameMember1}
         */
        @jakarta.annotation.Nullable
        public CapturedMessageResourceFromNameMember1 getCapturedMessageResourceFromNameMember1() {
            return this.backingStore.get("capturedMessageResourceFromNameMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCapturedMessageResourceFromNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCapturedMessageResourceFromNameMember1());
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
                writer.writeObjectValue(null, this.getCapturedMessageResourceFromNameMember1());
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
         * Sets the CapturedMessageResource_fromNameMember1 property value. Composed type representation for type {@link CapturedMessageResourceFromNameMember1}
         * @param value Value to set for the CapturedMessageResource_fromNameMember1 property.
         */
        public void setCapturedMessageResourceFromNameMember1(@jakarta.annotation.Nullable final CapturedMessageResourceFromNameMember1 value) {
            this.backingStore.set("capturedMessageResourceFromNameMember1", value);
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
