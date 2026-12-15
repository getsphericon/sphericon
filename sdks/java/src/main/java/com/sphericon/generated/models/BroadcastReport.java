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
 * Delivery report of a broadcast, per Channel (ADR 0080). A figure the broadcast&apos;s Channel doesnot report is null, never zero: Telegram reports no delivered, opened, bounced or complainedcount and so no open rate; SMS reports delivered and undelivered, and no opened, bounced orcomplained count or open rate; only SMS reports undelivered.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BroadcastReport implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BroadcastReport} and sets the default values.
     */
    public BroadcastReport() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BroadcastReport}
     */
    @jakarta.annotation.Nonnull
    public static BroadcastReport createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new BroadcastReport();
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
     * Gets the bouncedCount property value. Messages the provider reported bounced, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @return a {@link BroadcastReportBouncedCount}
     */
    @jakarta.annotation.Nullable
    public BroadcastReportBouncedCount getBouncedCount() {
        return this.backingStore.get("bouncedCount");
    }
    /**
     * Gets the cancelledCount property value. Recipients a Cancel left unsent: no message was created for them (ADR 0150). Zero unless the broadcast is cancelled.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCancelledCount() {
        return this.backingStore.get("cancelledCount");
    }
    /**
     * Gets the capturedCount property value. Messages that went through a Test inbox: captured, not delivered; they count as delivered too. Null off email.
     * @return a {@link BroadcastReportCapturedCount}
     */
    @jakarta.annotation.Nullable
    public BroadcastReportCapturedCount getCapturedCount() {
        return this.backingStore.get("capturedCount");
    }
    /**
     * Gets the clickedCount property value. Tracked messages that were clicked
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getClickedCount() {
        return this.backingStore.get("clickedCount");
    }
    /**
     * Gets the clickRate property value. Unique clicks  tracked messages sent (0-1)
     * @return a {@link Float}
     */
    @jakarta.annotation.Nullable
    public Float getClickRate() {
        return this.backingStore.get("clickRate");
    }
    /**
     * Gets the complainedCount property value. Messages a recipient complained about, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @return a {@link BroadcastReportComplainedCount}
     */
    @jakarta.annotation.Nullable
    public BroadcastReportComplainedCount getComplainedCount() {
        return this.backingStore.get("complainedCount");
    }
    /**
     * Gets the deliveredCount property value. Messages the provider reported delivered, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @return a {@link BroadcastReportDeliveredCount}
     */
    @jakarta.annotation.Nullable
    public BroadcastReportDeliveredCount getDeliveredCount() {
        return this.backingStore.get("deliveredCount");
    }
    /**
     * Gets the failedCount property value. Messages that failed to send
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getFailedCount() {
        return this.backingStore.get("failedCount");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(30);
        deserializerMap.put("bouncedCount", (n) -> { this.setBouncedCount(n.getObjectValue(BroadcastReportBouncedCount::createFromDiscriminatorValue)); });
        deserializerMap.put("cancelledCount", (n) -> { this.setCancelledCount(n.getIntegerValue()); });
        deserializerMap.put("capturedCount", (n) -> { this.setCapturedCount(n.getObjectValue(BroadcastReportCapturedCount::createFromDiscriminatorValue)); });
        deserializerMap.put("clickedCount", (n) -> { this.setClickedCount(n.getIntegerValue()); });
        deserializerMap.put("clickRate", (n) -> { this.setClickRate(n.getFloatValue()); });
        deserializerMap.put("complainedCount", (n) -> { this.setComplainedCount(n.getObjectValue(BroadcastReportComplainedCount::createFromDiscriminatorValue)); });
        deserializerMap.put("deliveredCount", (n) -> { this.setDeliveredCount(n.getObjectValue(BroadcastReportDeliveredCount::createFromDiscriminatorValue)); });
        deserializerMap.put("failedCount", (n) -> { this.setFailedCount(n.getIntegerValue()); });
        deserializerMap.put("firstDueAt", (n) -> { this.setFirstDueAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("holdReason", (n) -> { this.setHoldReason(n.getEnumValue(HoldReason::forValue)); });
        deserializerMap.put("lastDueAt", (n) -> { this.setLastDueAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("machineOpenedCount", (n) -> { this.setMachineOpenedCount(n.getObjectValue(OpenCount::createFromDiscriminatorValue)); });
        deserializerMap.put("mailboxProviders", (n) -> { this.setMailboxProviders(n.getCollectionOfObjectValues(MailboxProviderFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("notYetDueCount", (n) -> { this.setNotYetDueCount(n.getIntegerValue()); });
        deserializerMap.put("openedCount", (n) -> { this.setOpenedCount(n.getObjectValue(OpenCount::createFromDiscriminatorValue)); });
        deserializerMap.put("openRate", (n) -> { this.setOpenRate(n.getObjectValue(OpenRate::createFromDiscriminatorValue)); });
        deserializerMap.put("pendingCount", (n) -> { this.setPendingCount(n.getIntegerValue()); });
        deserializerMap.put("recipientsTotal", (n) -> { this.setRecipientsTotal(n.getIntegerValue()); });
        deserializerMap.put("revenue", (n) -> { this.setRevenue(n.getObjectValue(MessageRevenue::createFromDiscriminatorValue)); });
        deserializerMap.put("revenuePerRecipient", (n) -> { this.setRevenuePerRecipient(n.getObjectValue(RevenuePerRecipient::createFromDiscriminatorValue)); });
        deserializerMap.put("sendState", (n) -> { this.setSendState(n.getEnumValue(BroadcastSendState::forValue)); });
        deserializerMap.put("sentCount", (n) -> { this.setSentCount(n.getIntegerValue()); });
        deserializerMap.put("singleZoneCount", (n) -> { this.setSingleZoneCount(n.getObjectValue(BroadcastReportSingleZoneCount::createFromDiscriminatorValue)); });
        deserializerMap.put("skippedByReason", (n) -> { this.setSkippedByReason(n.getCollectionOfObjectValues(SkippedReasonCount::createFromDiscriminatorValue)); });
        deserializerMap.put("skippedCount", (n) -> { this.setSkippedCount(n.getIntegerValue()); });
        deserializerMap.put("unconfirmedCount", (n) -> { this.setUnconfirmedCount(n.getIntegerValue()); });
        deserializerMap.put("undeliveredCount", (n) -> { this.setUndeliveredCount(n.getObjectValue(BroadcastReportUndeliveredCount::createFromDiscriminatorValue)); });
        deserializerMap.put("unsubscribedCount", (n) -> { this.setUnsubscribedCount(n.getIntegerValue()); });
        deserializerMap.put("untrackedCount", (n) -> { this.setUntrackedCount(n.getIntegerValue()); });
        deserializerMap.put("waitingByCause", (n) -> { this.setWaitingByCause(n.getCollectionOfObjectValues(DeferralCauseCount::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the firstDueAt property value. When the first recipient is due, the first due moment of the broadcast; null unless a local-time broadcast has been frozen
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getFirstDueAt() {
        return this.backingStore.get("firstDueAt");
    }
    /**
     * Gets the holdReason property value. Why sending is currently held, when it is
     * @return a {@link HoldReason}
     */
    @jakarta.annotation.Nullable
    public HoldReason getHoldReason() {
        return this.backingStore.get("holdReason");
    }
    /**
     * Gets the lastDueAt property value. When the last recipient is due; null unless a local-time broadcast has been frozen
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getLastDueAt() {
        return this.backingStore.get("lastDueAt");
    }
    /**
     * Gets the machineOpenedCount property value. Distinct tracked messages opened by a machine; null only on a Channel that does not report opens
     * @return a {@link OpenCount}
     */
    @jakarta.annotation.Nullable
    public OpenCount getMachineOpenedCount() {
        return this.backingStore.get("machineOpenedCount");
    }
    /**
     * Gets the mailboxProviders property value. The email messages sent, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table&apos;s order, other last, then the row of the domains not yet looked up; the rows add up to the sent, delivered, bounced, complained and clicked counts. Read from the messages at any age (ADR 0215); null off email.
     * @return a {@link java.util.List<MailboxProviderFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<MailboxProviderFigures> getMailboxProviders() {
        return this.backingStore.get("mailboxProviders");
    }
    /**
     * Gets the notYetDueCount property value. The pending recipients whose due moment is still ahead; 0 unless the broadcast is sending under a local-time schedule
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getNotYetDueCount() {
        return this.backingStore.get("notYetDueCount");
    }
    /**
     * Gets the openedCount property value. Tracked messages that were opened; null on a Channel that cannot tell
     * @return a {@link OpenCount}
     */
    @jakarta.annotation.Nullable
    public OpenCount getOpenedCount() {
        return this.backingStore.get("openedCount");
    }
    /**
     * Gets the openRate property value. Unique opens  tracked messages sent (0-1); null on a Channel that reports no opens
     * @return a {@link OpenRate}
     */
    @jakarta.annotation.Nullable
    public OpenRate getOpenRate() {
        return this.backingStore.get("openRate");
    }
    /**
     * Gets the pendingCount property value. Recipients whose send has not ended yet; none on a cancelled broadcast but a message already handed over
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getPendingCount() {
        return this.backingStore.get("pendingCount");
    }
    /**
     * Gets the recipientsTotal property value. Recipients the broadcast targets
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRecipientsTotal() {
        return this.backingStore.get("recipientsTotal");
    }
    /**
     * Gets the revenue property value. Orders credited to the broadcast and their net revenue (ADR 0064)
     * @return a {@link MessageRevenue}
     */
    @jakarta.annotation.Nullable
    public MessageRevenue getRevenue() {
        return this.backingStore.get("revenue");
    }
    /**
     * Gets the revenuePerRecipient property value. The broadcast&apos;s attributed revenue over its tracked messages (ADR 0191), untracked messages excluded; not revenue per Contact
     * @return a {@link RevenuePerRecipient}
     */
    @jakarta.annotation.Nullable
    public RevenuePerRecipient getRevenuePerRecipient() {
        return this.backingStore.get("revenuePerRecipient");
    }
    /**
     * Gets the sendState property value. Where the broadcast is in its sending
     * @return a {@link BroadcastSendState}
     */
    @jakarta.annotation.Nullable
    public BroadcastSendState getSendState() {
        return this.backingStore.get("sendState");
    }
    /**
     * Gets the sentCount property value. Messages handed to the provider
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSentCount() {
        return this.backingStore.get("sentCount");
    }
    /**
     * Gets the singleZoneCount property value. Messages sent whose Sending window judged them by a single time zone (ADR 0134): the recipient could be in one zone only, so the window held exactly to its hours; null on a Channel with no Sending window
     * @return a {@link BroadcastReportSingleZoneCount}
     */
    @jakarta.annotation.Nullable
    public BroadcastReportSingleZoneCount getSingleZoneCount() {
        return this.backingStore.get("singleZoneCount");
    }
    /**
     * Gets the skippedByReason property value. The skipped recipients by Skipped reason (ADR 0178): every reason of the closed list in its order, one none was skipped for at zero; they add up to `skippedCount`
     * @return a {@link java.util.List<SkippedReasonCount>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<SkippedReasonCount> getSkippedByReason() {
        return this.backingStore.get("skippedByReason");
    }
    /**
     * Gets the skippedCount property value. Recipients skipped at send time (no destination any more, unsubscribed or suppressed after planning)
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSkippedCount() {
        return this.backingStore.get("skippedCount");
    }
    /**
     * Gets the unconfirmedCount property value. Messages handed to the provider whose answer never came (ADR 0245): they may or may not have gone out, and are never sent again. Not in `sentCount`
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUnconfirmedCount() {
        return this.backingStore.get("unconfirmedCount");
    }
    /**
     * Gets the undeliveredCount property value. Messages the provider reported undelivered (an SMS the carrier could not deliver), read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @return a {@link BroadcastReportUndeliveredCount}
     */
    @jakarta.annotation.Nullable
    public BroadcastReportUndeliveredCount getUndeliveredCount() {
        return this.backingStore.get("undeliveredCount");
    }
    /**
     * Gets the unsubscribedCount property value. Recipients that unsubscribed via this broadcast
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUnsubscribedCount() {
        return this.backingStore.get("unsubscribedCount");
    }
    /**
     * Gets the untrackedCount property value. Messages sent that are not tracked: sent untracked, or whose tracking was withdrawn since (ADR 0120). They count in no open or click figure, and the tracked messages are the sent count less these.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUntrackedCount() {
        return this.backingStore.get("untrackedCount");
    }
    /**
     * Gets the waitingByCause property value. The pending recipients whose send waits now, by the cause of its latest Deferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero; all zero once the broadcast is no longer sending
     * @return a {@link java.util.List<DeferralCauseCount>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<DeferralCauseCount> getWaitingByCause() {
        return this.backingStore.get("waitingByCause");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("bouncedCount", this.getBouncedCount());
        writer.writeIntegerValue("cancelledCount", this.getCancelledCount());
        writer.writeObjectValue("capturedCount", this.getCapturedCount());
        writer.writeIntegerValue("clickedCount", this.getClickedCount());
        writer.writeFloatValue("clickRate", this.getClickRate());
        writer.writeObjectValue("complainedCount", this.getComplainedCount());
        writer.writeObjectValue("deliveredCount", this.getDeliveredCount());
        writer.writeIntegerValue("failedCount", this.getFailedCount());
        writer.writeObjectValue("firstDueAt", this.getFirstDueAt());
        writer.writeEnumValue("holdReason", this.getHoldReason());
        writer.writeObjectValue("lastDueAt", this.getLastDueAt());
        writer.writeObjectValue("machineOpenedCount", this.getMachineOpenedCount());
        writer.writeCollectionOfObjectValues("mailboxProviders", this.getMailboxProviders());
        writer.writeIntegerValue("notYetDueCount", this.getNotYetDueCount());
        writer.writeObjectValue("openedCount", this.getOpenedCount());
        writer.writeObjectValue("openRate", this.getOpenRate());
        writer.writeIntegerValue("pendingCount", this.getPendingCount());
        writer.writeIntegerValue("recipientsTotal", this.getRecipientsTotal());
        writer.writeObjectValue("revenue", this.getRevenue());
        writer.writeObjectValue("revenuePerRecipient", this.getRevenuePerRecipient());
        writer.writeEnumValue("sendState", this.getSendState());
        writer.writeIntegerValue("sentCount", this.getSentCount());
        writer.writeObjectValue("singleZoneCount", this.getSingleZoneCount());
        writer.writeCollectionOfObjectValues("skippedByReason", this.getSkippedByReason());
        writer.writeIntegerValue("skippedCount", this.getSkippedCount());
        writer.writeIntegerValue("unconfirmedCount", this.getUnconfirmedCount());
        writer.writeObjectValue("undeliveredCount", this.getUndeliveredCount());
        writer.writeIntegerValue("unsubscribedCount", this.getUnsubscribedCount());
        writer.writeIntegerValue("untrackedCount", this.getUntrackedCount());
        writer.writeCollectionOfObjectValues("waitingByCause", this.getWaitingByCause());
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
     * Sets the bouncedCount property value. Messages the provider reported bounced, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @param value Value to set for the bouncedCount property.
     */
    public void setBouncedCount(@jakarta.annotation.Nullable final BroadcastReportBouncedCount value) {
        this.backingStore.set("bouncedCount", value);
    }
    /**
     * Sets the cancelledCount property value. Recipients a Cancel left unsent: no message was created for them (ADR 0150). Zero unless the broadcast is cancelled.
     * @param value Value to set for the cancelledCount property.
     */
    public void setCancelledCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("cancelledCount", value);
    }
    /**
     * Sets the capturedCount property value. Messages that went through a Test inbox: captured, not delivered; they count as delivered too. Null off email.
     * @param value Value to set for the capturedCount property.
     */
    public void setCapturedCount(@jakarta.annotation.Nullable final BroadcastReportCapturedCount value) {
        this.backingStore.set("capturedCount", value);
    }
    /**
     * Sets the clickedCount property value. Tracked messages that were clicked
     * @param value Value to set for the clickedCount property.
     */
    public void setClickedCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("clickedCount", value);
    }
    /**
     * Sets the clickRate property value. Unique clicks  tracked messages sent (0-1)
     * @param value Value to set for the clickRate property.
     */
    public void setClickRate(@jakarta.annotation.Nullable final Float value) {
        this.backingStore.set("clickRate", value);
    }
    /**
     * Sets the complainedCount property value. Messages a recipient complained about, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @param value Value to set for the complainedCount property.
     */
    public void setComplainedCount(@jakarta.annotation.Nullable final BroadcastReportComplainedCount value) {
        this.backingStore.set("complainedCount", value);
    }
    /**
     * Sets the deliveredCount property value. Messages the provider reported delivered, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @param value Value to set for the deliveredCount property.
     */
    public void setDeliveredCount(@jakarta.annotation.Nullable final BroadcastReportDeliveredCount value) {
        this.backingStore.set("deliveredCount", value);
    }
    /**
     * Sets the failedCount property value. Messages that failed to send
     * @param value Value to set for the failedCount property.
     */
    public void setFailedCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("failedCount", value);
    }
    /**
     * Sets the firstDueAt property value. When the first recipient is due, the first due moment of the broadcast; null unless a local-time broadcast has been frozen
     * @param value Value to set for the firstDueAt property.
     */
    public void setFirstDueAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("firstDueAt", value);
    }
    /**
     * Sets the holdReason property value. Why sending is currently held, when it is
     * @param value Value to set for the holdReason property.
     */
    public void setHoldReason(@jakarta.annotation.Nullable final HoldReason value) {
        this.backingStore.set("holdReason", value);
    }
    /**
     * Sets the lastDueAt property value. When the last recipient is due; null unless a local-time broadcast has been frozen
     * @param value Value to set for the lastDueAt property.
     */
    public void setLastDueAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("lastDueAt", value);
    }
    /**
     * Sets the machineOpenedCount property value. Distinct tracked messages opened by a machine; null only on a Channel that does not report opens
     * @param value Value to set for the machineOpenedCount property.
     */
    public void setMachineOpenedCount(@jakarta.annotation.Nullable final OpenCount value) {
        this.backingStore.set("machineOpenedCount", value);
    }
    /**
     * Sets the mailboxProviders property value. The email messages sent, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table&apos;s order, other last, then the row of the domains not yet looked up; the rows add up to the sent, delivered, bounced, complained and clicked counts. Read from the messages at any age (ADR 0215); null off email.
     * @param value Value to set for the mailboxProviders property.
     */
    public void setMailboxProviders(@jakarta.annotation.Nullable final java.util.List<MailboxProviderFigures> value) {
        this.backingStore.set("mailboxProviders", value);
    }
    /**
     * Sets the notYetDueCount property value. The pending recipients whose due moment is still ahead; 0 unless the broadcast is sending under a local-time schedule
     * @param value Value to set for the notYetDueCount property.
     */
    public void setNotYetDueCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("notYetDueCount", value);
    }
    /**
     * Sets the openedCount property value. Tracked messages that were opened; null on a Channel that cannot tell
     * @param value Value to set for the openedCount property.
     */
    public void setOpenedCount(@jakarta.annotation.Nullable final OpenCount value) {
        this.backingStore.set("openedCount", value);
    }
    /**
     * Sets the openRate property value. Unique opens  tracked messages sent (0-1); null on a Channel that reports no opens
     * @param value Value to set for the openRate property.
     */
    public void setOpenRate(@jakarta.annotation.Nullable final OpenRate value) {
        this.backingStore.set("openRate", value);
    }
    /**
     * Sets the pendingCount property value. Recipients whose send has not ended yet; none on a cancelled broadcast but a message already handed over
     * @param value Value to set for the pendingCount property.
     */
    public void setPendingCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("pendingCount", value);
    }
    /**
     * Sets the recipientsTotal property value. Recipients the broadcast targets
     * @param value Value to set for the recipientsTotal property.
     */
    public void setRecipientsTotal(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("recipientsTotal", value);
    }
    /**
     * Sets the revenue property value. Orders credited to the broadcast and their net revenue (ADR 0064)
     * @param value Value to set for the revenue property.
     */
    public void setRevenue(@jakarta.annotation.Nullable final MessageRevenue value) {
        this.backingStore.set("revenue", value);
    }
    /**
     * Sets the revenuePerRecipient property value. The broadcast&apos;s attributed revenue over its tracked messages (ADR 0191), untracked messages excluded; not revenue per Contact
     * @param value Value to set for the revenuePerRecipient property.
     */
    public void setRevenuePerRecipient(@jakarta.annotation.Nullable final RevenuePerRecipient value) {
        this.backingStore.set("revenuePerRecipient", value);
    }
    /**
     * Sets the sendState property value. Where the broadcast is in its sending
     * @param value Value to set for the sendState property.
     */
    public void setSendState(@jakarta.annotation.Nullable final BroadcastSendState value) {
        this.backingStore.set("sendState", value);
    }
    /**
     * Sets the sentCount property value. Messages handed to the provider
     * @param value Value to set for the sentCount property.
     */
    public void setSentCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("sentCount", value);
    }
    /**
     * Sets the singleZoneCount property value. Messages sent whose Sending window judged them by a single time zone (ADR 0134): the recipient could be in one zone only, so the window held exactly to its hours; null on a Channel with no Sending window
     * @param value Value to set for the singleZoneCount property.
     */
    public void setSingleZoneCount(@jakarta.annotation.Nullable final BroadcastReportSingleZoneCount value) {
        this.backingStore.set("singleZoneCount", value);
    }
    /**
     * Sets the skippedByReason property value. The skipped recipients by Skipped reason (ADR 0178): every reason of the closed list in its order, one none was skipped for at zero; they add up to `skippedCount`
     * @param value Value to set for the skippedByReason property.
     */
    public void setSkippedByReason(@jakarta.annotation.Nullable final java.util.List<SkippedReasonCount> value) {
        this.backingStore.set("skippedByReason", value);
    }
    /**
     * Sets the skippedCount property value. Recipients skipped at send time (no destination any more, unsubscribed or suppressed after planning)
     * @param value Value to set for the skippedCount property.
     */
    public void setSkippedCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("skippedCount", value);
    }
    /**
     * Sets the unconfirmedCount property value. Messages handed to the provider whose answer never came (ADR 0245): they may or may not have gone out, and are never sent again. Not in `sentCount`
     * @param value Value to set for the unconfirmedCount property.
     */
    public void setUnconfirmedCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("unconfirmedCount", value);
    }
    /**
     * Sets the undeliveredCount property value. Messages the provider reported undelivered (an SMS the carrier could not deliver), read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @param value Value to set for the undeliveredCount property.
     */
    public void setUndeliveredCount(@jakarta.annotation.Nullable final BroadcastReportUndeliveredCount value) {
        this.backingStore.set("undeliveredCount", value);
    }
    /**
     * Sets the unsubscribedCount property value. Recipients that unsubscribed via this broadcast
     * @param value Value to set for the unsubscribedCount property.
     */
    public void setUnsubscribedCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("unsubscribedCount", value);
    }
    /**
     * Sets the untrackedCount property value. Messages sent that are not tracked: sent untracked, or whose tracking was withdrawn since (ADR 0120). They count in no open or click figure, and the tracked messages are the sent count less these.
     * @param value Value to set for the untrackedCount property.
     */
    public void setUntrackedCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("untrackedCount", value);
    }
    /**
     * Sets the waitingByCause property value. The pending recipients whose send waits now, by the cause of its latest Deferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero; all zero once the broadcast is no longer sending
     * @param value Value to set for the waitingByCause property.
     */
    public void setWaitingByCause(@jakarta.annotation.Nullable final java.util.List<DeferralCauseCount> value) {
        this.backingStore.set("waitingByCause", value);
    }
    /**
     * Composed type wrapper for classes {@link BroadcastReportBouncedCountMember1}, {@link Integer}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class BroadcastReportBouncedCount implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link BroadcastReportBouncedCount} and sets the default values.
         */
        public BroadcastReportBouncedCount() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link BroadcastReportBouncedCount}
         */
        @jakarta.annotation.Nonnull
        public static BroadcastReportBouncedCount createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final BroadcastReportBouncedCount result = new BroadcastReportBouncedCount();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setBroadcastReportBouncedCountMember1(new BroadcastReportBouncedCountMember1());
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
         * Gets the BroadcastReport_bouncedCountMember1 property value. Composed type representation for type {@link BroadcastReportBouncedCountMember1}
         * @return a {@link BroadcastReportBouncedCountMember1}
         */
        @jakarta.annotation.Nullable
        public BroadcastReportBouncedCountMember1 getBroadcastReportBouncedCountMember1() {
            return this.backingStore.get("broadcastReportBouncedCountMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getBroadcastReportBouncedCountMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getBroadcastReportBouncedCountMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getBroadcastReportBouncedCountMember1());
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
         * Sets the BroadcastReport_bouncedCountMember1 property value. Composed type representation for type {@link BroadcastReportBouncedCountMember1}
         * @param value Value to set for the BroadcastReport_bouncedCountMember1 property.
         */
        public void setBroadcastReportBouncedCountMember1(@jakarta.annotation.Nullable final BroadcastReportBouncedCountMember1 value) {
            this.backingStore.set("broadcastReportBouncedCountMember1", value);
        }
        /**
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link BroadcastReportCapturedCountMember1}, {@link Integer}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class BroadcastReportCapturedCount implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link BroadcastReportCapturedCount} and sets the default values.
         */
        public BroadcastReportCapturedCount() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link BroadcastReportCapturedCount}
         */
        @jakarta.annotation.Nonnull
        public static BroadcastReportCapturedCount createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final BroadcastReportCapturedCount result = new BroadcastReportCapturedCount();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setBroadcastReportCapturedCountMember1(new BroadcastReportCapturedCountMember1());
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
         * Gets the BroadcastReport_capturedCountMember1 property value. Composed type representation for type {@link BroadcastReportCapturedCountMember1}
         * @return a {@link BroadcastReportCapturedCountMember1}
         */
        @jakarta.annotation.Nullable
        public BroadcastReportCapturedCountMember1 getBroadcastReportCapturedCountMember1() {
            return this.backingStore.get("broadcastReportCapturedCountMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getBroadcastReportCapturedCountMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getBroadcastReportCapturedCountMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getBroadcastReportCapturedCountMember1());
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
         * Sets the BroadcastReport_capturedCountMember1 property value. Composed type representation for type {@link BroadcastReportCapturedCountMember1}
         * @param value Value to set for the BroadcastReport_capturedCountMember1 property.
         */
        public void setBroadcastReportCapturedCountMember1(@jakarta.annotation.Nullable final BroadcastReportCapturedCountMember1 value) {
            this.backingStore.set("broadcastReportCapturedCountMember1", value);
        }
        /**
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link BroadcastReportComplainedCountMember1}, {@link Integer}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class BroadcastReportComplainedCount implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link BroadcastReportComplainedCount} and sets the default values.
         */
        public BroadcastReportComplainedCount() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link BroadcastReportComplainedCount}
         */
        @jakarta.annotation.Nonnull
        public static BroadcastReportComplainedCount createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final BroadcastReportComplainedCount result = new BroadcastReportComplainedCount();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setBroadcastReportComplainedCountMember1(new BroadcastReportComplainedCountMember1());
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
         * Gets the BroadcastReport_complainedCountMember1 property value. Composed type representation for type {@link BroadcastReportComplainedCountMember1}
         * @return a {@link BroadcastReportComplainedCountMember1}
         */
        @jakarta.annotation.Nullable
        public BroadcastReportComplainedCountMember1 getBroadcastReportComplainedCountMember1() {
            return this.backingStore.get("broadcastReportComplainedCountMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getBroadcastReportComplainedCountMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getBroadcastReportComplainedCountMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getBroadcastReportComplainedCountMember1());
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
         * Sets the BroadcastReport_complainedCountMember1 property value. Composed type representation for type {@link BroadcastReportComplainedCountMember1}
         * @param value Value to set for the BroadcastReport_complainedCountMember1 property.
         */
        public void setBroadcastReportComplainedCountMember1(@jakarta.annotation.Nullable final BroadcastReportComplainedCountMember1 value) {
            this.backingStore.set("broadcastReportComplainedCountMember1", value);
        }
        /**
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link BroadcastReportDeliveredCountMember1}, {@link Integer}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class BroadcastReportDeliveredCount implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link BroadcastReportDeliveredCount} and sets the default values.
         */
        public BroadcastReportDeliveredCount() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link BroadcastReportDeliveredCount}
         */
        @jakarta.annotation.Nonnull
        public static BroadcastReportDeliveredCount createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final BroadcastReportDeliveredCount result = new BroadcastReportDeliveredCount();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setBroadcastReportDeliveredCountMember1(new BroadcastReportDeliveredCountMember1());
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
         * Gets the BroadcastReport_deliveredCountMember1 property value. Composed type representation for type {@link BroadcastReportDeliveredCountMember1}
         * @return a {@link BroadcastReportDeliveredCountMember1}
         */
        @jakarta.annotation.Nullable
        public BroadcastReportDeliveredCountMember1 getBroadcastReportDeliveredCountMember1() {
            return this.backingStore.get("broadcastReportDeliveredCountMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getBroadcastReportDeliveredCountMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getBroadcastReportDeliveredCountMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getBroadcastReportDeliveredCountMember1());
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
         * Sets the BroadcastReport_deliveredCountMember1 property value. Composed type representation for type {@link BroadcastReportDeliveredCountMember1}
         * @param value Value to set for the BroadcastReport_deliveredCountMember1 property.
         */
        public void setBroadcastReportDeliveredCountMember1(@jakarta.annotation.Nullable final BroadcastReportDeliveredCountMember1 value) {
            this.backingStore.set("broadcastReportDeliveredCountMember1", value);
        }
        /**
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link BroadcastReportSingleZoneCountMember1}, {@link Integer}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class BroadcastReportSingleZoneCount implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link BroadcastReportSingleZoneCount} and sets the default values.
         */
        public BroadcastReportSingleZoneCount() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link BroadcastReportSingleZoneCount}
         */
        @jakarta.annotation.Nonnull
        public static BroadcastReportSingleZoneCount createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final BroadcastReportSingleZoneCount result = new BroadcastReportSingleZoneCount();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setBroadcastReportSingleZoneCountMember1(new BroadcastReportSingleZoneCountMember1());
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
         * Gets the BroadcastReport_singleZoneCountMember1 property value. Composed type representation for type {@link BroadcastReportSingleZoneCountMember1}
         * @return a {@link BroadcastReportSingleZoneCountMember1}
         */
        @jakarta.annotation.Nullable
        public BroadcastReportSingleZoneCountMember1 getBroadcastReportSingleZoneCountMember1() {
            return this.backingStore.get("broadcastReportSingleZoneCountMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getBroadcastReportSingleZoneCountMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getBroadcastReportSingleZoneCountMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getBroadcastReportSingleZoneCountMember1());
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
         * Sets the BroadcastReport_singleZoneCountMember1 property value. Composed type representation for type {@link BroadcastReportSingleZoneCountMember1}
         * @param value Value to set for the BroadcastReport_singleZoneCountMember1 property.
         */
        public void setBroadcastReportSingleZoneCountMember1(@jakarta.annotation.Nullable final BroadcastReportSingleZoneCountMember1 value) {
            this.backingStore.set("broadcastReportSingleZoneCountMember1", value);
        }
        /**
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link BroadcastReportUndeliveredCountMember1}, {@link Integer}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class BroadcastReportUndeliveredCount implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link BroadcastReportUndeliveredCount} and sets the default values.
         */
        public BroadcastReportUndeliveredCount() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link BroadcastReportUndeliveredCount}
         */
        @jakarta.annotation.Nonnull
        public static BroadcastReportUndeliveredCount createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final BroadcastReportUndeliveredCount result = new BroadcastReportUndeliveredCount();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setBroadcastReportUndeliveredCountMember1(new BroadcastReportUndeliveredCountMember1());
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
         * Gets the BroadcastReport_undeliveredCountMember1 property value. Composed type representation for type {@link BroadcastReportUndeliveredCountMember1}
         * @return a {@link BroadcastReportUndeliveredCountMember1}
         */
        @jakarta.annotation.Nullable
        public BroadcastReportUndeliveredCountMember1 getBroadcastReportUndeliveredCountMember1() {
            return this.backingStore.get("broadcastReportUndeliveredCountMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getBroadcastReportUndeliveredCountMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getBroadcastReportUndeliveredCountMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getBroadcastReportUndeliveredCountMember1());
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
         * Sets the BroadcastReport_undeliveredCountMember1 property value. Composed type representation for type {@link BroadcastReportUndeliveredCountMember1}
         * @param value Value to set for the BroadcastReport_undeliveredCountMember1 property.
         */
        public void setBroadcastReportUndeliveredCountMember1(@jakarta.annotation.Nullable final BroadcastReportUndeliveredCountMember1 value) {
            this.backingStore.set("broadcastReportUndeliveredCountMember1", value);
        }
        /**
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
    }
}
