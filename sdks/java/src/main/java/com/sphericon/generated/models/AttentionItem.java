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
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * One current item in the Workspace&apos;s Needs attention report.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AttentionItem implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AttentionItem} and sets the default values.
     */
    public AttentionItem() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AttentionItem}
     */
    @jakarta.annotation.Nonnull
    public static AttentionItem createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AttentionItem();
    }
    /**
     * Gets the abuse property value. The Sending domain, the rate and the counts behind a `deliverabilityWarning` item, one item per Sending domain and rate.
     * @return a {@link AbuseWarning}
     */
    @jakarta.annotation.Nullable
    public AbuseWarning getAbuse() {
        return this.backingStore.get("abuse");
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
     * Gets the affectedAutomations property value. Automations whose quiet Triggers are explained by this Quiet Event source (ADR 0164).
     * @return a {@link java.util.List<AttentionAutomationObject>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AttentionAutomationObject> getAffectedAutomations() {
        return this.backingStore.get("affectedAutomations");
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
     * Gets the bounces property value. The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, set on a `broadcastHeld` item whose Broadcast is held for them only.
     * @return a {@link AttentionBounces}
     */
    @jakarta.annotation.Nullable
    public AttentionBounces getBounces() {
        return this.backingStore.get("bounces");
    }
    /**
     * Gets the contentRefusals property value. The figures of an SMS broadcast held for repeated content refusals (ADR 0290).
     * @return a {@link AttentionContentRefusals}
     */
    @jakarta.annotation.Nullable
    public AttentionContentRefusals getContentRefusals() {
        return this.backingStore.get("contentRefusals");
    }
    /**
     * Gets the count property value. How many the item stands for: failed runs of an Automation, the estimated audience of a `scheduledBroadcastOverSendCap` Broadcast, the Sender rejections of a `mailboxProviderRejectsSendingDomain` item, 1 for every other kind.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCount() {
        return this.backingStore.get("count");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(16);
        deserializerMap.put("abuse", (n) -> { this.setAbuse(n.getObjectValue(AbuseWarning::createFromDiscriminatorValue)); });
        deserializerMap.put("affectedAutomations", (n) -> { this.setAffectedAutomations(n.getCollectionOfObjectValues(AttentionAutomationObject::createFromDiscriminatorValue)); });
        deserializerMap.put("bounces", (n) -> { this.setBounces(n.getObjectValue(AttentionBounces::createFromDiscriminatorValue)); });
        deserializerMap.put("contentRefusals", (n) -> { this.setContentRefusals(n.getObjectValue(AttentionContentRefusals::createFromDiscriminatorValue)); });
        deserializerMap.put("count", (n) -> { this.setCount(n.getIntegerValue()); });
        deserializerMap.put("holdReason", (n) -> { this.setHoldReason(n.getEnumValue(HoldReason::forValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(AttentionKind::forValue)); });
        deserializerMap.put("mailboxProvider", (n) -> { this.setMailboxProvider(n.getEnumValue(MailboxProvider::forValue)); });
        deserializerMap.put("object", (n) -> { this.setObject(n.getObjectValue(AttentionObject::createFromDiscriminatorValue)); });
        deserializerMap.put("severity", (n) -> { this.setSeverity(n.getEnumValue(AttentionSeverity::forValue)); });
        deserializerMap.put("since", (n) -> { this.setSince(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("statusCode", (n) -> { this.setStatusCode(n.getObjectValue(AttentionItemStatusCode::createFromDiscriminatorValue)); });
        deserializerMap.put("streamId", (n) -> { this.setStreamId(n.getStringValue()); });
        deserializerMap.put("streamName", (n) -> { this.setStreamName(n.getStringValue()); });
        deserializerMap.put("topicId", (n) -> { this.setTopicId(n.getStringValue()); });
        deserializerMap.put("topicName", (n) -> { this.setTopicName(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the holdReason property value. The reason a broadcast is held or an automation cannot send.
     * @return a {@link HoldReason}
     */
    @jakarta.annotation.Nullable
    public HoldReason getHoldReason() {
        return this.backingStore.get("holdReason");
    }
    /**
     * Gets the kind property value. What a Needs attention item is about
     * @return a {@link AttentionKind}
     */
    @jakarta.annotation.Nullable
    public AttentionKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the mailboxProvider property value. The Mailbox provider that rejects the Sending domain&apos;s mail, set on a `mailboxProviderRejectsSendingDomain` item only.
     * @return a {@link MailboxProvider}
     */
    @jakarta.annotation.Nullable
    public MailboxProvider getMailboxProvider() {
        return this.backingStore.get("mailboxProvider");
    }
    /**
     * Gets the object property value. The affected object, null when the console&apos;s item has no individual object.
     * @return a {@link AttentionObject}
     */
    @jakarta.annotation.Nullable
    public AttentionObject getObject() {
        return this.backingStore.get("object");
    }
    /**
     * Gets the severity property value. What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
     * @return a {@link AttentionSeverity}
     */
    @jakarta.annotation.Nullable
    public AttentionSeverity getSeverity() {
        return this.backingStore.get("severity");
    }
    /**
     * Gets the since property value. When the problem began, when known.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getSince() {
        return this.backingStore.get("since");
    }
    /**
     * Gets the statusCode property value. The most frequent enhanced status code of the rejections, set on a `mailboxProviderRejectsSendingDomain` item only. The provider&apos;s answer is left out: it can quote the recipient&apos;s address.
     * @return a {@link AttentionItemStatusCode}
     */
    @jakarta.annotation.Nullable
    public AttentionItemStatusCode getStatusCode() {
        return this.backingStore.get("statusCode");
    }
    /**
     * Gets the streamId property value. The Import stream a `connectionImportStreamNotOffered` item is about, by its stable identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getStreamId() {
        return this.backingStore.get("streamId");
    }
    /**
     * Gets the streamName property value. The name the adapter&apos;s manifest last gave that Import stream
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getStreamName() {
        return this.backingStore.get("streamName");
    }
    /**
     * Gets the topicId property value. The topic a `connectionTopicNotOffered` item is about, by its stable identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTopicId() {
        return this.backingStore.get("topicId");
    }
    /**
     * Gets the topicName property value. The name the adapter&apos;s manifest last gave that topic
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTopicName() {
        return this.backingStore.get("topicName");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("abuse", this.getAbuse());
        writer.writeCollectionOfObjectValues("affectedAutomations", this.getAffectedAutomations());
        writer.writeObjectValue("bounces", this.getBounces());
        writer.writeObjectValue("contentRefusals", this.getContentRefusals());
        writer.writeIntegerValue("count", this.getCount());
        writer.writeEnumValue("holdReason", this.getHoldReason());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeEnumValue("mailboxProvider", this.getMailboxProvider());
        writer.writeObjectValue("object", this.getObject());
        writer.writeEnumValue("severity", this.getSeverity());
        writer.writeObjectValue("since", this.getSince());
        writer.writeObjectValue("statusCode", this.getStatusCode());
        writer.writeStringValue("streamId", this.getStreamId());
        writer.writeStringValue("streamName", this.getStreamName());
        writer.writeStringValue("topicId", this.getTopicId());
        writer.writeStringValue("topicName", this.getTopicName());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the abuse property value. The Sending domain, the rate and the counts behind a `deliverabilityWarning` item, one item per Sending domain and rate.
     * @param value Value to set for the abuse property.
     */
    public void setAbuse(@jakarta.annotation.Nullable final AbuseWarning value) {
        this.backingStore.set("abuse", value);
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the affectedAutomations property value. Automations whose quiet Triggers are explained by this Quiet Event source (ADR 0164).
     * @param value Value to set for the affectedAutomations property.
     */
    public void setAffectedAutomations(@jakarta.annotation.Nullable final java.util.List<AttentionAutomationObject> value) {
        this.backingStore.set("affectedAutomations", value);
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
     * Sets the bounces property value. The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, set on a `broadcastHeld` item whose Broadcast is held for them only.
     * @param value Value to set for the bounces property.
     */
    public void setBounces(@jakarta.annotation.Nullable final AttentionBounces value) {
        this.backingStore.set("bounces", value);
    }
    /**
     * Sets the contentRefusals property value. The figures of an SMS broadcast held for repeated content refusals (ADR 0290).
     * @param value Value to set for the contentRefusals property.
     */
    public void setContentRefusals(@jakarta.annotation.Nullable final AttentionContentRefusals value) {
        this.backingStore.set("contentRefusals", value);
    }
    /**
     * Sets the count property value. How many the item stands for: failed runs of an Automation, the estimated audience of a `scheduledBroadcastOverSendCap` Broadcast, the Sender rejections of a `mailboxProviderRejectsSendingDomain` item, 1 for every other kind.
     * @param value Value to set for the count property.
     */
    public void setCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("count", value);
    }
    /**
     * Sets the holdReason property value. The reason a broadcast is held or an automation cannot send.
     * @param value Value to set for the holdReason property.
     */
    public void setHoldReason(@jakarta.annotation.Nullable final HoldReason value) {
        this.backingStore.set("holdReason", value);
    }
    /**
     * Sets the kind property value. What a Needs attention item is about
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final AttentionKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the mailboxProvider property value. The Mailbox provider that rejects the Sending domain&apos;s mail, set on a `mailboxProviderRejectsSendingDomain` item only.
     * @param value Value to set for the mailboxProvider property.
     */
    public void setMailboxProvider(@jakarta.annotation.Nullable final MailboxProvider value) {
        this.backingStore.set("mailboxProvider", value);
    }
    /**
     * Sets the object property value. The affected object, null when the console&apos;s item has no individual object.
     * @param value Value to set for the object property.
     */
    public void setObject(@jakarta.annotation.Nullable final AttentionObject value) {
        this.backingStore.set("object", value);
    }
    /**
     * Sets the severity property value. What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
     * @param value Value to set for the severity property.
     */
    public void setSeverity(@jakarta.annotation.Nullable final AttentionSeverity value) {
        this.backingStore.set("severity", value);
    }
    /**
     * Sets the since property value. When the problem began, when known.
     * @param value Value to set for the since property.
     */
    public void setSince(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("since", value);
    }
    /**
     * Sets the statusCode property value. The most frequent enhanced status code of the rejections, set on a `mailboxProviderRejectsSendingDomain` item only. The provider&apos;s answer is left out: it can quote the recipient&apos;s address.
     * @param value Value to set for the statusCode property.
     */
    public void setStatusCode(@jakarta.annotation.Nullable final AttentionItemStatusCode value) {
        this.backingStore.set("statusCode", value);
    }
    /**
     * Sets the streamId property value. The Import stream a `connectionImportStreamNotOffered` item is about, by its stable identifier
     * @param value Value to set for the streamId property.
     */
    public void setStreamId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("streamId", value);
    }
    /**
     * Sets the streamName property value. The name the adapter&apos;s manifest last gave that Import stream
     * @param value Value to set for the streamName property.
     */
    public void setStreamName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("streamName", value);
    }
    /**
     * Sets the topicId property value. The topic a `connectionTopicNotOffered` item is about, by its stable identifier
     * @param value Value to set for the topicId property.
     */
    public void setTopicId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("topicId", value);
    }
    /**
     * Sets the topicName property value. The name the adapter&apos;s manifest last gave that topic
     * @param value Value to set for the topicName property.
     */
    public void setTopicName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("topicName", value);
    }
    /**
     * Composed type wrapper for classes {@link AttentionItemStatusCodeMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AttentionItemStatusCode implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AttentionItemStatusCode} and sets the default values.
         */
        public AttentionItemStatusCode() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AttentionItemStatusCode}
         */
        @jakarta.annotation.Nonnull
        public static AttentionItemStatusCode createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AttentionItemStatusCode result = new AttentionItemStatusCode();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setAttentionItemStatusCodeMember1(new AttentionItemStatusCodeMember1());
            }
            return result;
        }
        /**
         * Gets the AttentionItem_statusCodeMember1 property value. Composed type representation for type {@link AttentionItemStatusCodeMember1}
         * @return a {@link AttentionItemStatusCodeMember1}
         */
        @jakarta.annotation.Nullable
        public AttentionItemStatusCodeMember1 getAttentionItemStatusCodeMember1() {
            return this.backingStore.get("attentionItemStatusCodeMember1");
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
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getAttentionItemStatusCodeMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAttentionItemStatusCodeMember1());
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
                writer.writeObjectValue(null, this.getAttentionItemStatusCodeMember1());
            }
        }
        /**
         * Sets the AttentionItem_statusCodeMember1 property value. Composed type representation for type {@link AttentionItemStatusCodeMember1}
         * @param value Value to set for the AttentionItem_statusCodeMember1 property.
         */
        public void setAttentionItemStatusCodeMember1(@jakarta.annotation.Nullable final AttentionItemStatusCodeMember1 value) {
            this.backingStore.set("attentionItemStatusCodeMember1", value);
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
}
