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
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getAutomationId() {
        return this.backingStore.get("automationId");
    }
    /**
     * Gets the automationStepId property value. Id of the automation Step that produced the message, the same in every version
     * @return a {@link StepId}
     */
    @jakarta.annotation.Nullable
    public StepId getAutomationStepId() {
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
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getBouncedAt() {
        return this.backingStore.get("bouncedAt");
    }
    /**
     * Gets the broadcastId property value. Broadcast that produced the message
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getBroadcastId() {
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
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getClickedAt() {
        return this.backingStore.get("clickedAt");
    }
    /**
     * Gets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getComplainedAt() {
        return this.backingStore.get("complainedAt");
    }
    /**
     * Gets the contentRefusedAt property value. When the SMS provider refused the message for its content, at send time or in a final delivery report
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getContentRefusedAt() {
        return this.backingStore.get("contentRefusedAt");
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
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getDeliveredAt() {
        return this.backingStore.get("deliveredAt");
    }
    /**
     * Gets the deliveryState property value. Where the message is in its delivery
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDeliveryState() {
        return this.backingStore.get("deliveryState");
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
     * @return a {@link ContactExportOutboundMessageDestinations}
     */
    @jakarta.annotation.Nullable
    public ContactExportOutboundMessageDestinations getDestinations() {
        return this.backingStore.get("destinations");
    }
    /**
     * Gets the failure property value. What a failed message failed with
     * @return a {@link ContactExportOutboundMessageFailure}
     */
    @jakarta.annotation.Nullable
    public ContactExportOutboundMessageFailure getFailure() {
        return this.backingStore.get("failure");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(31);
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("automationStepId", (n) -> { this.setAutomationStepId(n.getObjectValue(StepId::createFromDiscriminatorValue)); });
        deserializerMap.put("bouncedAt", (n) -> { this.setBouncedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("broadcastId", (n) -> { this.setBroadcastId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("captured", (n) -> { this.setCaptured(n.getBooleanValue()); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getStringValue()); });
        deserializerMap.put("claimedAt", (n) -> { this.setClaimedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("clickedAt", (n) -> { this.setClickedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("complainedAt", (n) -> { this.setComplainedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("contentRefusedAt", (n) -> { this.setContentRefusedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("deliveredAt", (n) -> { this.setDeliveredAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("deliveryState", (n) -> { this.setDeliveryState(n.getStringValue()); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getStringValue()); });
        deserializerMap.put("destinations", (n) -> { this.setDestinations(n.getObjectValue(ContactExportOutboundMessageDestinations::createFromDiscriminatorValue)); });
        deserializerMap.put("failure", (n) -> { this.setFailure(n.getObjectValue(ContactExportOutboundMessageFailure::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getStringValue()); });
        deserializerMap.put("openedAt", (n) -> { this.setOpenedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("providerMessageId", (n) -> { this.setProviderMessageId(n.getObjectValue(ContactExportOutboundMessageProviderMessageId::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingDomain", (n) -> { this.setSendingDomain(n.getObjectValue(ContactExportOutboundMessageSendingDomain::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getObjectValue(SendingSource::createFromDiscriminatorValue)); });
        deserializerMap.put("sentAt", (n) -> { this.setSentAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("skippedReason", (n) -> { this.setSkippedReason(n.getEnumValue(SkippedReason::forValue)); });
        deserializerMap.put("templateId", (n) -> { this.setTemplateId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("tracked", (n) -> { this.setTracked(n.getBooleanValue()); });
        deserializerMap.put("trackingDecidedAt", (n) -> { this.setTrackingDecidedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("trackingWithdrawnAt", (n) -> { this.setTrackingWithdrawnAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("undeliveredAt", (n) -> { this.setUndeliveredAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("undeliveredCode", (n) -> { this.setUndeliveredCode(n.getObjectValue(ContactExportOutboundMessageUndeliveredCode::createFromDiscriminatorValue)); });
        deserializerMap.put("unsubscribedAt", (n) -> { this.setUnsubscribedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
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
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getOpenedAt() {
        return this.backingStore.get("openedAt");
    }
    /**
     * Gets the providerMessageId property value. The provider&apos;s message id
     * @return a {@link ContactExportOutboundMessageProviderMessageId}
     */
    @jakarta.annotation.Nullable
    public ContactExportOutboundMessageProviderMessageId getProviderMessageId() {
        return this.backingStore.get("providerMessageId");
    }
    /**
     * Gets the sendingDomain property value. Sending domain
     * @return a {@link ContactExportOutboundMessageSendingDomain}
     */
    @jakarta.annotation.Nullable
    public ContactExportOutboundMessageSendingDomain getSendingDomain() {
        return this.backingStore.get("sendingDomain");
    }
    /**
     * Gets the sendingSource property value. The unsubscribe Sending source; null for a transactional or confirmation message
     * @return a {@link SendingSource}
     */
    @jakarta.annotation.Nullable
    public SendingSource getSendingSource() {
        return this.backingStore.get("sendingSource");
    }
    /**
     * Gets the sentAt property value. When the message was sent
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getSentAt() {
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
     * Gets the templateId property value. Template the message was rendered from
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getTemplateId() {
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
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getTrackingDecidedAt() {
        return this.backingStore.get("trackingDecidedAt");
    }
    /**
     * Gets the trackingWithdrawnAt property value. When the message&apos;s tracking was withdrawn (a refusal of the contact&apos;s, or the Workspace&apos;sdefault turned to `dont_track`); null while it was not
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getTrackingWithdrawnAt() {
        return this.backingStore.get("trackingWithdrawnAt");
    }
    /**
     * Gets the undeliveredAt property value. When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getUndeliveredAt() {
        return this.backingStore.get("undeliveredAt");
    }
    /**
     * Gets the undeliveredCode property value. The provider&apos;s error code of the undelivered report (Twilio&apos;s ErrorCode)
     * @return a {@link ContactExportOutboundMessageUndeliveredCode}
     */
    @jakarta.annotation.Nullable
    public ContactExportOutboundMessageUndeliveredCode getUndeliveredCode() {
        return this.backingStore.get("undeliveredCode");
    }
    /**
     * Gets the unsubscribedAt property value. When the contact first opted out by a link in the message, null when they did not
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getUnsubscribedAt() {
        return this.backingStore.get("unsubscribedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("automationId", this.getAutomationId());
        writer.writeObjectValue("automationStepId", this.getAutomationStepId());
        writer.writeObjectValue("bouncedAt", this.getBouncedAt());
        writer.writeObjectValue("broadcastId", this.getBroadcastId());
        writer.writeBooleanValue("captured", this.getCaptured());
        writer.writeStringValue("channel", this.getChannel());
        writer.writeOffsetDateTimeValue("claimedAt", this.getClaimedAt());
        writer.writeObjectValue("clickedAt", this.getClickedAt());
        writer.writeObjectValue("complainedAt", this.getComplainedAt());
        writer.writeObjectValue("contentRefusedAt", this.getContentRefusedAt());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("deliveredAt", this.getDeliveredAt());
        writer.writeStringValue("deliveryState", this.getDeliveryState());
        writer.writeStringValue("destination", this.getDestination());
        writer.writeObjectValue("destinations", this.getDestinations());
        writer.writeObjectValue("failure", this.getFailure());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("kind", this.getKind());
        writer.writeObjectValue("openedAt", this.getOpenedAt());
        writer.writeObjectValue("providerMessageId", this.getProviderMessageId());
        writer.writeObjectValue("sendingDomain", this.getSendingDomain());
        writer.writeObjectValue("sendingSource", this.getSendingSource());
        writer.writeObjectValue("sentAt", this.getSentAt());
        writer.writeEnumValue("skippedReason", this.getSkippedReason());
        writer.writeObjectValue("templateId", this.getTemplateId());
        writer.writeBooleanValue("tracked", this.getTracked());
        writer.writeObjectValue("trackingDecidedAt", this.getTrackingDecidedAt());
        writer.writeObjectValue("trackingWithdrawnAt", this.getTrackingWithdrawnAt());
        writer.writeObjectValue("undeliveredAt", this.getUndeliveredAt());
        writer.writeObjectValue("undeliveredCode", this.getUndeliveredCode());
        writer.writeObjectValue("unsubscribedAt", this.getUnsubscribedAt());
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
    public void setAutomationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("automationId", value);
    }
    /**
     * Sets the automationStepId property value. Id of the automation Step that produced the message, the same in every version
     * @param value Value to set for the automationStepId property.
     */
    public void setAutomationStepId(@jakarta.annotation.Nullable final StepId value) {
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
    public void setBouncedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("bouncedAt", value);
    }
    /**
     * Sets the broadcastId property value. Broadcast that produced the message
     * @param value Value to set for the broadcastId property.
     */
    public void setBroadcastId(@jakarta.annotation.Nullable final EntityId value) {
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
    public void setClickedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("clickedAt", value);
    }
    /**
     * Sets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @param value Value to set for the complainedAt property.
     */
    public void setComplainedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("complainedAt", value);
    }
    /**
     * Sets the contentRefusedAt property value. When the SMS provider refused the message for its content, at send time or in a final delivery report
     * @param value Value to set for the contentRefusedAt property.
     */
    public void setContentRefusedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("contentRefusedAt", value);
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
    public void setDeliveredAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("deliveredAt", value);
    }
    /**
     * Sets the deliveryState property value. Where the message is in its delivery
     * @param value Value to set for the deliveryState property.
     */
    public void setDeliveryState(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("deliveryState", value);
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
    public void setDestinations(@jakarta.annotation.Nullable final ContactExportOutboundMessageDestinations value) {
        this.backingStore.set("destinations", value);
    }
    /**
     * Sets the failure property value. What a failed message failed with
     * @param value Value to set for the failure property.
     */
    public void setFailure(@jakarta.annotation.Nullable final ContactExportOutboundMessageFailure value) {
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
    public void setOpenedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("openedAt", value);
    }
    /**
     * Sets the providerMessageId property value. The provider&apos;s message id
     * @param value Value to set for the providerMessageId property.
     */
    public void setProviderMessageId(@jakarta.annotation.Nullable final ContactExportOutboundMessageProviderMessageId value) {
        this.backingStore.set("providerMessageId", value);
    }
    /**
     * Sets the sendingDomain property value. Sending domain
     * @param value Value to set for the sendingDomain property.
     */
    public void setSendingDomain(@jakarta.annotation.Nullable final ContactExportOutboundMessageSendingDomain value) {
        this.backingStore.set("sendingDomain", value);
    }
    /**
     * Sets the sendingSource property value. The unsubscribe Sending source; null for a transactional or confirmation message
     * @param value Value to set for the sendingSource property.
     */
    public void setSendingSource(@jakarta.annotation.Nullable final SendingSource value) {
        this.backingStore.set("sendingSource", value);
    }
    /**
     * Sets the sentAt property value. When the message was sent
     * @param value Value to set for the sentAt property.
     */
    public void setSentAt(@jakarta.annotation.Nullable final Timestamp value) {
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
     * Sets the templateId property value. Template the message was rendered from
     * @param value Value to set for the templateId property.
     */
    public void setTemplateId(@jakarta.annotation.Nullable final EntityId value) {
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
    public void setTrackingDecidedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("trackingDecidedAt", value);
    }
    /**
     * Sets the trackingWithdrawnAt property value. When the message&apos;s tracking was withdrawn (a refusal of the contact&apos;s, or the Workspace&apos;sdefault turned to `dont_track`); null while it was not
     * @param value Value to set for the trackingWithdrawnAt property.
     */
    public void setTrackingWithdrawnAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("trackingWithdrawnAt", value);
    }
    /**
     * Sets the undeliveredAt property value. When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after
     * @param value Value to set for the undeliveredAt property.
     */
    public void setUndeliveredAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("undeliveredAt", value);
    }
    /**
     * Sets the undeliveredCode property value. The provider&apos;s error code of the undelivered report (Twilio&apos;s ErrorCode)
     * @param value Value to set for the undeliveredCode property.
     */
    public void setUndeliveredCode(@jakarta.annotation.Nullable final ContactExportOutboundMessageUndeliveredCode value) {
        this.backingStore.set("undeliveredCode", value);
    }
    /**
     * Sets the unsubscribedAt property value. When the contact first opted out by a link in the message, null when they did not
     * @param value Value to set for the unsubscribedAt property.
     */
    public void setUnsubscribedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("unsubscribedAt", value);
    }
    /**
     * Composed type wrapper for classes {@link ContactExportOutboundMessageDestinationsMember1}, {@link java.util.List<String>}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactExportOutboundMessageDestinations implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactExportOutboundMessageDestinations} and sets the default values.
         */
        public ContactExportOutboundMessageDestinations() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactExportOutboundMessageDestinations}
         */
        @jakarta.annotation.Nonnull
        public static ContactExportOutboundMessageDestinations createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactExportOutboundMessageDestinations result = new ContactExportOutboundMessageDestinations();
            if (parseNode.getCollectionOfPrimitiveValues(String.class) != null) {
                result.setString(parseNode.getCollectionOfPrimitiveValues(String.class));
            } else {
                result.setContactExportOutboundMessageDestinationsMember1(new ContactExportOutboundMessageDestinationsMember1());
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
         * Gets the ContactExportOutboundMessage_destinationsMember1 property value. Composed type representation for type {@link ContactExportOutboundMessageDestinationsMember1}
         * @return a {@link ContactExportOutboundMessageDestinationsMember1}
         */
        @jakarta.annotation.Nullable
        public ContactExportOutboundMessageDestinationsMember1 getContactExportOutboundMessageDestinationsMember1() {
            return this.backingStore.get("contactExportOutboundMessageDestinationsMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactExportOutboundMessageDestinationsMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactExportOutboundMessageDestinationsMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link java.util.List<String>}
         * @return a {@link java.util.List<String>}
         */
        @jakarta.annotation.Nullable
        public java.util.List<String> getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeCollectionOfPrimitiveValues(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getContactExportOutboundMessageDestinationsMember1());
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
         * Sets the ContactExportOutboundMessage_destinationsMember1 property value. Composed type representation for type {@link ContactExportOutboundMessageDestinationsMember1}
         * @param value Value to set for the ContactExportOutboundMessage_destinationsMember1 property.
         */
        public void setContactExportOutboundMessageDestinationsMember1(@jakarta.annotation.Nullable final ContactExportOutboundMessageDestinationsMember1 value) {
            this.backingStore.set("contactExportOutboundMessageDestinationsMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link java.util.List<String>}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final java.util.List<String> value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link ContactExportOutboundMessageFailureMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactExportOutboundMessageFailure implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactExportOutboundMessageFailure} and sets the default values.
         */
        public ContactExportOutboundMessageFailure() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactExportOutboundMessageFailure}
         */
        @jakarta.annotation.Nonnull
        public static ContactExportOutboundMessageFailure createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactExportOutboundMessageFailure result = new ContactExportOutboundMessageFailure();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactExportOutboundMessageFailureMember1(new ContactExportOutboundMessageFailureMember1());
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
         * Gets the ContactExportOutboundMessage_failureMember1 property value. Composed type representation for type {@link ContactExportOutboundMessageFailureMember1}
         * @return a {@link ContactExportOutboundMessageFailureMember1}
         */
        @jakarta.annotation.Nullable
        public ContactExportOutboundMessageFailureMember1 getContactExportOutboundMessageFailureMember1() {
            return this.backingStore.get("contactExportOutboundMessageFailureMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactExportOutboundMessageFailureMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactExportOutboundMessageFailureMember1());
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
                writer.writeObjectValue(null, this.getContactExportOutboundMessageFailureMember1());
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
         * Sets the ContactExportOutboundMessage_failureMember1 property value. Composed type representation for type {@link ContactExportOutboundMessageFailureMember1}
         * @param value Value to set for the ContactExportOutboundMessage_failureMember1 property.
         */
        public void setContactExportOutboundMessageFailureMember1(@jakarta.annotation.Nullable final ContactExportOutboundMessageFailureMember1 value) {
            this.backingStore.set("contactExportOutboundMessageFailureMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link ContactExportOutboundMessageProviderMessageIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactExportOutboundMessageProviderMessageId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactExportOutboundMessageProviderMessageId} and sets the default values.
         */
        public ContactExportOutboundMessageProviderMessageId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactExportOutboundMessageProviderMessageId}
         */
        @jakarta.annotation.Nonnull
        public static ContactExportOutboundMessageProviderMessageId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactExportOutboundMessageProviderMessageId result = new ContactExportOutboundMessageProviderMessageId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactExportOutboundMessageProviderMessageIdMember1(new ContactExportOutboundMessageProviderMessageIdMember1());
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
         * Gets the ContactExportOutboundMessage_providerMessageIdMember1 property value. Composed type representation for type {@link ContactExportOutboundMessageProviderMessageIdMember1}
         * @return a {@link ContactExportOutboundMessageProviderMessageIdMember1}
         */
        @jakarta.annotation.Nullable
        public ContactExportOutboundMessageProviderMessageIdMember1 getContactExportOutboundMessageProviderMessageIdMember1() {
            return this.backingStore.get("contactExportOutboundMessageProviderMessageIdMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactExportOutboundMessageProviderMessageIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactExportOutboundMessageProviderMessageIdMember1());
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
                writer.writeObjectValue(null, this.getContactExportOutboundMessageProviderMessageIdMember1());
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
         * Sets the ContactExportOutboundMessage_providerMessageIdMember1 property value. Composed type representation for type {@link ContactExportOutboundMessageProviderMessageIdMember1}
         * @param value Value to set for the ContactExportOutboundMessage_providerMessageIdMember1 property.
         */
        public void setContactExportOutboundMessageProviderMessageIdMember1(@jakarta.annotation.Nullable final ContactExportOutboundMessageProviderMessageIdMember1 value) {
            this.backingStore.set("contactExportOutboundMessageProviderMessageIdMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link ContactExportOutboundMessageSendingDomainMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactExportOutboundMessageSendingDomain implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactExportOutboundMessageSendingDomain} and sets the default values.
         */
        public ContactExportOutboundMessageSendingDomain() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactExportOutboundMessageSendingDomain}
         */
        @jakarta.annotation.Nonnull
        public static ContactExportOutboundMessageSendingDomain createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactExportOutboundMessageSendingDomain result = new ContactExportOutboundMessageSendingDomain();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactExportOutboundMessageSendingDomainMember1(new ContactExportOutboundMessageSendingDomainMember1());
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
         * Gets the ContactExportOutboundMessage_sendingDomainMember1 property value. Composed type representation for type {@link ContactExportOutboundMessageSendingDomainMember1}
         * @return a {@link ContactExportOutboundMessageSendingDomainMember1}
         */
        @jakarta.annotation.Nullable
        public ContactExportOutboundMessageSendingDomainMember1 getContactExportOutboundMessageSendingDomainMember1() {
            return this.backingStore.get("contactExportOutboundMessageSendingDomainMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactExportOutboundMessageSendingDomainMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactExportOutboundMessageSendingDomainMember1());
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
                writer.writeObjectValue(null, this.getContactExportOutboundMessageSendingDomainMember1());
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
         * Sets the ContactExportOutboundMessage_sendingDomainMember1 property value. Composed type representation for type {@link ContactExportOutboundMessageSendingDomainMember1}
         * @param value Value to set for the ContactExportOutboundMessage_sendingDomainMember1 property.
         */
        public void setContactExportOutboundMessageSendingDomainMember1(@jakarta.annotation.Nullable final ContactExportOutboundMessageSendingDomainMember1 value) {
            this.backingStore.set("contactExportOutboundMessageSendingDomainMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link ContactExportOutboundMessageUndeliveredCodeMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactExportOutboundMessageUndeliveredCode implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactExportOutboundMessageUndeliveredCode} and sets the default values.
         */
        public ContactExportOutboundMessageUndeliveredCode() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactExportOutboundMessageUndeliveredCode}
         */
        @jakarta.annotation.Nonnull
        public static ContactExportOutboundMessageUndeliveredCode createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactExportOutboundMessageUndeliveredCode result = new ContactExportOutboundMessageUndeliveredCode();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactExportOutboundMessageUndeliveredCodeMember1(new ContactExportOutboundMessageUndeliveredCodeMember1());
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
         * Gets the ContactExportOutboundMessage_undeliveredCodeMember1 property value. Composed type representation for type {@link ContactExportOutboundMessageUndeliveredCodeMember1}
         * @return a {@link ContactExportOutboundMessageUndeliveredCodeMember1}
         */
        @jakarta.annotation.Nullable
        public ContactExportOutboundMessageUndeliveredCodeMember1 getContactExportOutboundMessageUndeliveredCodeMember1() {
            return this.backingStore.get("contactExportOutboundMessageUndeliveredCodeMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactExportOutboundMessageUndeliveredCodeMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactExportOutboundMessageUndeliveredCodeMember1());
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
                writer.writeObjectValue(null, this.getContactExportOutboundMessageUndeliveredCodeMember1());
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
         * Sets the ContactExportOutboundMessage_undeliveredCodeMember1 property value. Composed type representation for type {@link ContactExportOutboundMessageUndeliveredCodeMember1}
         * @param value Value to set for the ContactExportOutboundMessage_undeliveredCodeMember1 property.
         */
        public void setContactExportOutboundMessageUndeliveredCodeMember1(@jakarta.annotation.Nullable final ContactExportOutboundMessageUndeliveredCodeMember1 value) {
            this.backingStore.set("contactExportOutboundMessageUndeliveredCodeMember1", value);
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
