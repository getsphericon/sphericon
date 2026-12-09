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
 * Delivery metadata of one outbound message; the rendered message is not included
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ContactExportOutboundMessage implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ContactExportOutboundMessage} and sets the default values.
     */
    public ContactExportOutboundMessage() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ContactExportOutboundMessage}
     */
    @jakarta.annotation.Nonnull
    public static ContactExportOutboundMessage createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ContactExportOutboundMessage();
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
     * Gets the automationId property value. Automation that produced the message
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAutomationId() {
        return this.backingStore.get("automationId");
    }
    /**
     * Gets the automationStepId property value. Id of the automation Step that produced the message, the same in every version
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAutomationStepId() {
        return this.backingStore.get("automationStepId");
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
     * Gets the bouncedAt property value. When the provider first reported the message bounced
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBouncedAt() {
        return this.backingStore.get("bouncedAt");
    }
    /**
     * Gets the broadcastId property value. Broadcast that produced the message
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBroadcastId() {
        return this.backingStore.get("broadcastId");
    }
    /**
     * Gets the captured property value. True when the message went through a Test inbox: captured, not delivered
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCaptured() {
        return this.backingStore.get("captured");
    }
    /**
     * Gets the channel property value. Channel the message was sent over
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the claimedAt property value. When the send was claimed
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getClaimedAt() {
        return this.backingStore.get("claimedAt");
    }
    /**
     * Gets the clickedAt property value. When the contact first clicked a link of the message (a person, not a mail client)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getClickedAt() {
        return this.backingStore.get("clickedAt");
    }
    /**
     * Gets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getComplainedAt() {
        return this.backingStore.get("complainedAt");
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
     * Gets the deliveredAt property value. When the provider first reported the message delivered
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDeliveredAt() {
        return this.backingStore.get("deliveredAt");
    }
    /**
     * Gets the destination property value. Address the message was sent to
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * Gets the destinations property value. Every address a message rendered once for several went to (a Telegram message to thecontact&apos;s chats), `destination` among them; null for a message to one
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getDestinations() {
        return this.backingStore.get("destinations");
    }
    /**
     * Gets the failure property value. What a failed message failed with
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFailure() {
        return this.backingStore.get("failure");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(29);
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getStringValue()); });
        deserializerMap.put("automationStepId", (n) -> { this.setAutomationStepId(n.getStringValue()); });
        deserializerMap.put("bouncedAt", (n) -> { this.setBouncedAt(n.getStringValue()); });
        deserializerMap.put("broadcastId", (n) -> { this.setBroadcastId(n.getStringValue()); });
        deserializerMap.put("captured", (n) -> { this.setCaptured(n.getBooleanValue()); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getStringValue()); });
        deserializerMap.put("claimedAt", (n) -> { this.setClaimedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("clickedAt", (n) -> { this.setClickedAt(n.getStringValue()); });
        deserializerMap.put("complainedAt", (n) -> { this.setComplainedAt(n.getStringValue()); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("deliveredAt", (n) -> { this.setDeliveredAt(n.getStringValue()); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getStringValue()); });
        deserializerMap.put("destinations", (n) -> { this.setDestinations(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("failure", (n) -> { this.setFailure(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getStringValue()); });
        deserializerMap.put("openedAt", (n) -> { this.setOpenedAt(n.getStringValue()); });
        deserializerMap.put("providerMessageId", (n) -> { this.setProviderMessageId(n.getStringValue()); });
        deserializerMap.put("sendingDomain", (n) -> { this.setSendingDomain(n.getStringValue()); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getObjectValue(ContactExportOutboundMessageSendingSource::createFromDiscriminatorValue)); });
        deserializerMap.put("sentAt", (n) -> { this.setSentAt(n.getStringValue()); });
        deserializerMap.put("skippedReason", (n) -> { this.setSkippedReason(n.getEnumValue(SkippedReason::forValue)); });
        deserializerMap.put("status", (n) -> { this.setStatus(n.getStringValue()); });
        deserializerMap.put("templateId", (n) -> { this.setTemplateId(n.getStringValue()); });
        deserializerMap.put("tracked", (n) -> { this.setTracked(n.getBooleanValue()); });
        deserializerMap.put("trackingDecidedAt", (n) -> { this.setTrackingDecidedAt(n.getStringValue()); });
        deserializerMap.put("trackingWithdrawnAt", (n) -> { this.setTrackingWithdrawnAt(n.getStringValue()); });
        deserializerMap.put("undeliveredAt", (n) -> { this.setUndeliveredAt(n.getStringValue()); });
        deserializerMap.put("undeliveredCode", (n) -> { this.setUndeliveredCode(n.getStringValue()); });
        return deserializerMap;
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
     * Gets the kind property value. What kind of send produced the message
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the openedAt property value. When the contact first opened the message (a person, not a mail client)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getOpenedAt() {
        return this.backingStore.get("openedAt");
    }
    /**
     * Gets the providerMessageId property value. The provider&apos;s message id
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getProviderMessageId() {
        return this.backingStore.get("providerMessageId");
    }
    /**
     * Gets the sendingDomain property value. Sending domain
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSendingDomain() {
        return this.backingStore.get("sendingDomain");
    }
    /**
     * Gets the sendingSource property value. The unsubscribe Sending source; null for a transactional or confirmation message
     * @return a {@link ContactExportOutboundMessageSendingSource}
     */
    @jakarta.annotation.Nullable
    public ContactExportOutboundMessageSendingSource getSendingSource() {
        return this.backingStore.get("sendingSource");
    }
    /**
     * Gets the sentAt property value. When the message was sent
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSentAt() {
        return this.backingStore.get("sentAt");
    }
    /**
     * Gets the skippedReason property value. Why a skipped message was skipped
     * @return a {@link SkippedReason}
     */
    @jakarta.annotation.Nullable
    public SkippedReason getSkippedReason() {
        return this.backingStore.get("skippedReason");
    }
    /**
     * Gets the status property value. Delivery status
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getStatus() {
        return this.backingStore.get("status");
    }
    /**
     * Gets the templateId property value. Template the message was rendered from
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTemplateId() {
        return this.backingStore.get("templateId");
    }
    /**
     * Gets the tracked property value. Whether the message went out tracked: with an open pixel and its links rewritten, or itslinks made Short tracked links (ADR 0120). False for a message no render decided (skippedbefore its render, or not rendered yet)
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getTracked() {
        return this.backingStore.get("tracked");
    }
    /**
     * Gets the trackingDecidedAt property value. When a render decided whether the message goes out tracked; null for a message no renderdecided, and for one sent before the moment was recorded, which went out tracked
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTrackingDecidedAt() {
        return this.backingStore.get("trackingDecidedAt");
    }
    /**
     * Gets the trackingWithdrawnAt property value. When the message&apos;s tracking was withdrawn (a refusal of the contact&apos;s, or the Workspace&apos;sdefault turned to `dont_track`); null while it was not
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTrackingWithdrawnAt() {
        return this.backingStore.get("trackingWithdrawnAt");
    }
    /**
     * Gets the undeliveredAt property value. When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getUndeliveredAt() {
        return this.backingStore.get("undeliveredAt");
    }
    /**
     * Gets the undeliveredCode property value. The provider&apos;s error code of the undelivered report (Twilio&apos;s ErrorCode)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getUndeliveredCode() {
        return this.backingStore.get("undeliveredCode");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("automationId", this.getAutomationId());
        writer.writeStringValue("automationStepId", this.getAutomationStepId());
        writer.writeStringValue("bouncedAt", this.getBouncedAt());
        writer.writeStringValue("broadcastId", this.getBroadcastId());
        writer.writeBooleanValue("captured", this.getCaptured());
        writer.writeStringValue("channel", this.getChannel());
        writer.writeOffsetDateTimeValue("claimedAt", this.getClaimedAt());
        writer.writeStringValue("clickedAt", this.getClickedAt());
        writer.writeStringValue("complainedAt", this.getComplainedAt());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeStringValue("deliveredAt", this.getDeliveredAt());
        writer.writeStringValue("destination", this.getDestination());
        writer.writeCollectionOfPrimitiveValues("destinations", this.getDestinations());
        writer.writeStringValue("failure", this.getFailure());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("kind", this.getKind());
        writer.writeStringValue("openedAt", this.getOpenedAt());
        writer.writeStringValue("providerMessageId", this.getProviderMessageId());
        writer.writeStringValue("sendingDomain", this.getSendingDomain());
        writer.writeObjectValue("sendingSource", this.getSendingSource());
        writer.writeStringValue("sentAt", this.getSentAt());
        writer.writeEnumValue("skippedReason", this.getSkippedReason());
        writer.writeStringValue("status", this.getStatus());
        writer.writeStringValue("templateId", this.getTemplateId());
        writer.writeBooleanValue("tracked", this.getTracked());
        writer.writeStringValue("trackingDecidedAt", this.getTrackingDecidedAt());
        writer.writeStringValue("trackingWithdrawnAt", this.getTrackingWithdrawnAt());
        writer.writeStringValue("undeliveredAt", this.getUndeliveredAt());
        writer.writeStringValue("undeliveredCode", this.getUndeliveredCode());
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
     * Sets the automationId property value. Automation that produced the message
     * @param value Value to set for the automationId property.
     */
    public void setAutomationId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("automationId", value);
    }
    /**
     * Sets the automationStepId property value. Id of the automation Step that produced the message, the same in every version
     * @param value Value to set for the automationStepId property.
     */
    public void setAutomationStepId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("automationStepId", value);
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
     * Sets the bouncedAt property value. When the provider first reported the message bounced
     * @param value Value to set for the bouncedAt property.
     */
    public void setBouncedAt(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("bouncedAt", value);
    }
    /**
     * Sets the broadcastId property value. Broadcast that produced the message
     * @param value Value to set for the broadcastId property.
     */
    public void setBroadcastId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("broadcastId", value);
    }
    /**
     * Sets the captured property value. True when the message went through a Test inbox: captured, not delivered
     * @param value Value to set for the captured property.
     */
    public void setCaptured(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("captured", value);
    }
    /**
     * Sets the channel property value. Channel the message was sent over
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the claimedAt property value. When the send was claimed
     * @param value Value to set for the claimedAt property.
     */
    public void setClaimedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("claimedAt", value);
    }
    /**
     * Sets the clickedAt property value. When the contact first clicked a link of the message (a person, not a mail client)
     * @param value Value to set for the clickedAt property.
     */
    public void setClickedAt(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("clickedAt", value);
    }
    /**
     * Sets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @param value Value to set for the complainedAt property.
     */
    public void setComplainedAt(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("complainedAt", value);
    }
    /**
     * Sets the createdAt property value. Creation timestamp
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the deliveredAt property value. When the provider first reported the message delivered
     * @param value Value to set for the deliveredAt property.
     */
    public void setDeliveredAt(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("deliveredAt", value);
    }
    /**
     * Sets the destination property value. Address the message was sent to
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the destinations property value. Every address a message rendered once for several went to (a Telegram message to thecontact&apos;s chats), `destination` among them; null for a message to one
     * @param value Value to set for the destinations property.
     */
    public void setDestinations(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("destinations", value);
    }
    /**
     * Sets the failure property value. What a failed message failed with
     * @param value Value to set for the failure property.
     */
    public void setFailure(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("failure", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the kind property value. What kind of send produced the message
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the openedAt property value. When the contact first opened the message (a person, not a mail client)
     * @param value Value to set for the openedAt property.
     */
    public void setOpenedAt(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("openedAt", value);
    }
    /**
     * Sets the providerMessageId property value. The provider&apos;s message id
     * @param value Value to set for the providerMessageId property.
     */
    public void setProviderMessageId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("providerMessageId", value);
    }
    /**
     * Sets the sendingDomain property value. Sending domain
     * @param value Value to set for the sendingDomain property.
     */
    public void setSendingDomain(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("sendingDomain", value);
    }
    /**
     * Sets the sendingSource property value. The unsubscribe Sending source; null for a transactional or confirmation message
     * @param value Value to set for the sendingSource property.
     */
    public void setSendingSource(@jakarta.annotation.Nullable final ContactExportOutboundMessageSendingSource value) {
        this.backingStore.set("sendingSource", value);
    }
    /**
     * Sets the sentAt property value. When the message was sent
     * @param value Value to set for the sentAt property.
     */
    public void setSentAt(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("sentAt", value);
    }
    /**
     * Sets the skippedReason property value. Why a skipped message was skipped
     * @param value Value to set for the skippedReason property.
     */
    public void setSkippedReason(@jakarta.annotation.Nullable final SkippedReason value) {
        this.backingStore.set("skippedReason", value);
    }
    /**
     * Sets the status property value. Delivery status
     * @param value Value to set for the status property.
     */
    public void setStatus(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("status", value);
    }
    /**
     * Sets the templateId property value. Template the message was rendered from
     * @param value Value to set for the templateId property.
     */
    public void setTemplateId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("templateId", value);
    }
    /**
     * Sets the tracked property value. Whether the message went out tracked: with an open pixel and its links rewritten, or itslinks made Short tracked links (ADR 0120). False for a message no render decided (skippedbefore its render, or not rendered yet)
     * @param value Value to set for the tracked property.
     */
    public void setTracked(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("tracked", value);
    }
    /**
     * Sets the trackingDecidedAt property value. When a render decided whether the message goes out tracked; null for a message no renderdecided, and for one sent before the moment was recorded, which went out tracked
     * @param value Value to set for the trackingDecidedAt property.
     */
    public void setTrackingDecidedAt(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("trackingDecidedAt", value);
    }
    /**
     * Sets the trackingWithdrawnAt property value. When the message&apos;s tracking was withdrawn (a refusal of the contact&apos;s, or the Workspace&apos;sdefault turned to `dont_track`); null while it was not
     * @param value Value to set for the trackingWithdrawnAt property.
     */
    public void setTrackingWithdrawnAt(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("trackingWithdrawnAt", value);
    }
    /**
     * Sets the undeliveredAt property value. When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after
     * @param value Value to set for the undeliveredAt property.
     */
    public void setUndeliveredAt(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("undeliveredAt", value);
    }
    /**
     * Sets the undeliveredCode property value. The provider&apos;s error code of the undelivered report (Twilio&apos;s ErrorCode)
     * @param value Value to set for the undeliveredCode property.
     */
    public void setUndeliveredCode(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("undeliveredCode", value);
    }
}
