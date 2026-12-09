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
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getBouncedCount() {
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
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCapturedCount() {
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
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getComplainedCount() {
        return this.backingStore.get("complainedCount");
    }
    /**
     * Gets the deliveredCount property value. Messages the provider reported delivered, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getDeliveredCount() {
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(26);
        deserializerMap.put("bouncedCount", (n) -> { this.setBouncedCount(n.getIntegerValue()); });
        deserializerMap.put("cancelledCount", (n) -> { this.setCancelledCount(n.getIntegerValue()); });
        deserializerMap.put("capturedCount", (n) -> { this.setCapturedCount(n.getIntegerValue()); });
        deserializerMap.put("clickedCount", (n) -> { this.setClickedCount(n.getIntegerValue()); });
        deserializerMap.put("clickRate", (n) -> { this.setClickRate(n.getFloatValue()); });
        deserializerMap.put("complainedCount", (n) -> { this.setComplainedCount(n.getIntegerValue()); });
        deserializerMap.put("deliveredCount", (n) -> { this.setDeliveredCount(n.getIntegerValue()); });
        deserializerMap.put("failedCount", (n) -> { this.setFailedCount(n.getIntegerValue()); });
        deserializerMap.put("holdReason", (n) -> { this.setHoldReason(n.getEnumValue(HoldReason::forValue)); });
        deserializerMap.put("machineOpenedCount", (n) -> { this.setMachineOpenedCount(n.getObjectValue(BroadcastReportMachineOpenedCount::createFromDiscriminatorValue)); });
        deserializerMap.put("mailboxProviders", (n) -> { this.setMailboxProviders(n.getCollectionOfObjectValues(MailboxProviderFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("openedCount", (n) -> { this.setOpenedCount(n.getObjectValue(BroadcastReportOpenedCount::createFromDiscriminatorValue)); });
        deserializerMap.put("openRate", (n) -> { this.setOpenRate(n.getObjectValue(BroadcastReportOpenRate::createFromDiscriminatorValue)); });
        deserializerMap.put("pendingCount", (n) -> { this.setPendingCount(n.getIntegerValue()); });
        deserializerMap.put("recipientsTotal", (n) -> { this.setRecipientsTotal(n.getIntegerValue()); });
        deserializerMap.put("revenue", (n) -> { this.setRevenue(n.getObjectValue(MessageRevenue::createFromDiscriminatorValue)); });
        deserializerMap.put("revenuePerRecipient", (n) -> { this.setRevenuePerRecipient(n.getObjectValue(RevenuePerRecipient::createFromDiscriminatorValue)); });
        deserializerMap.put("sentCount", (n) -> { this.setSentCount(n.getIntegerValue()); });
        deserializerMap.put("singleZoneCount", (n) -> { this.setSingleZoneCount(n.getIntegerValue()); });
        deserializerMap.put("skippedByReason", (n) -> { this.setSkippedByReason(n.getCollectionOfObjectValues(SkippedReasonCount::createFromDiscriminatorValue)); });
        deserializerMap.put("skippedCount", (n) -> { this.setSkippedCount(n.getIntegerValue()); });
        deserializerMap.put("status", (n) -> { this.setStatus(n.getEnumValue(BroadcastStatus::forValue)); });
        deserializerMap.put("undeliveredCount", (n) -> { this.setUndeliveredCount(n.getIntegerValue()); });
        deserializerMap.put("unsubscribedCount", (n) -> { this.setUnsubscribedCount(n.getIntegerValue()); });
        deserializerMap.put("untrackedCount", (n) -> { this.setUntrackedCount(n.getIntegerValue()); });
        deserializerMap.put("waitingByCause", (n) -> { this.setWaitingByCause(n.getCollectionOfObjectValues(DeferralCauseCount::createFromDiscriminatorValue)); });
        return deserializerMap;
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
     * Gets the machineOpenedCount property value. Distinct tracked messages opened by a machine; null only on a Channel that does not report opens
     * @return a {@link BroadcastReportMachineOpenedCount}
     */
    @jakarta.annotation.Nullable
    public BroadcastReportMachineOpenedCount getMachineOpenedCount() {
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
     * Gets the openedCount property value. Tracked messages that were opened; null on a Channel that cannot tell
     * @return a {@link BroadcastReportOpenedCount}
     */
    @jakarta.annotation.Nullable
    public BroadcastReportOpenedCount getOpenedCount() {
        return this.backingStore.get("openedCount");
    }
    /**
     * Gets the openRate property value. Unique opens  tracked messages sent (0-1); null on a Channel that reports no opens
     * @return a {@link BroadcastReportOpenRate}
     */
    @jakarta.annotation.Nullable
    public BroadcastReportOpenRate getOpenRate() {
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
     * Gets the sentCount property value. Messages handed to the provider
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSentCount() {
        return this.backingStore.get("sentCount");
    }
    /**
     * Gets the singleZoneCount property value. Messages sent whose Sending window judged them by a single time zone (ADR 0134): the recipient could be in one zone only, so the window held exactly to its hours; null on a Channel with no Sending window
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSingleZoneCount() {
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
     * Gets the status property value. Lifecycle status
     * @return a {@link BroadcastStatus}
     */
    @jakarta.annotation.Nullable
    public BroadcastStatus getStatus() {
        return this.backingStore.get("status");
    }
    /**
     * Gets the undeliveredCount property value. Messages the provider reported undelivered (an SMS the carrier could not deliver), read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUndeliveredCount() {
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
        writer.writeIntegerValue("bouncedCount", this.getBouncedCount());
        writer.writeIntegerValue("cancelledCount", this.getCancelledCount());
        writer.writeIntegerValue("capturedCount", this.getCapturedCount());
        writer.writeIntegerValue("clickedCount", this.getClickedCount());
        writer.writeFloatValue("clickRate", this.getClickRate());
        writer.writeIntegerValue("complainedCount", this.getComplainedCount());
        writer.writeIntegerValue("deliveredCount", this.getDeliveredCount());
        writer.writeIntegerValue("failedCount", this.getFailedCount());
        writer.writeEnumValue("holdReason", this.getHoldReason());
        writer.writeObjectValue("machineOpenedCount", this.getMachineOpenedCount());
        writer.writeCollectionOfObjectValues("mailboxProviders", this.getMailboxProviders());
        writer.writeObjectValue("openedCount", this.getOpenedCount());
        writer.writeObjectValue("openRate", this.getOpenRate());
        writer.writeIntegerValue("pendingCount", this.getPendingCount());
        writer.writeIntegerValue("recipientsTotal", this.getRecipientsTotal());
        writer.writeObjectValue("revenue", this.getRevenue());
        writer.writeObjectValue("revenuePerRecipient", this.getRevenuePerRecipient());
        writer.writeIntegerValue("sentCount", this.getSentCount());
        writer.writeIntegerValue("singleZoneCount", this.getSingleZoneCount());
        writer.writeCollectionOfObjectValues("skippedByReason", this.getSkippedByReason());
        writer.writeIntegerValue("skippedCount", this.getSkippedCount());
        writer.writeEnumValue("status", this.getStatus());
        writer.writeIntegerValue("undeliveredCount", this.getUndeliveredCount());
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
    public void setBouncedCount(@jakarta.annotation.Nullable final Integer value) {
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
    public void setCapturedCount(@jakarta.annotation.Nullable final Integer value) {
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
    public void setComplainedCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("complainedCount", value);
    }
    /**
     * Sets the deliveredCount property value. Messages the provider reported delivered, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @param value Value to set for the deliveredCount property.
     */
    public void setDeliveredCount(@jakarta.annotation.Nullable final Integer value) {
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
     * Sets the holdReason property value. Why sending is currently held, when it is
     * @param value Value to set for the holdReason property.
     */
    public void setHoldReason(@jakarta.annotation.Nullable final HoldReason value) {
        this.backingStore.set("holdReason", value);
    }
    /**
     * Sets the machineOpenedCount property value. Distinct tracked messages opened by a machine; null only on a Channel that does not report opens
     * @param value Value to set for the machineOpenedCount property.
     */
    public void setMachineOpenedCount(@jakarta.annotation.Nullable final BroadcastReportMachineOpenedCount value) {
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
     * Sets the openedCount property value. Tracked messages that were opened; null on a Channel that cannot tell
     * @param value Value to set for the openedCount property.
     */
    public void setOpenedCount(@jakarta.annotation.Nullable final BroadcastReportOpenedCount value) {
        this.backingStore.set("openedCount", value);
    }
    /**
     * Sets the openRate property value. Unique opens  tracked messages sent (0-1); null on a Channel that reports no opens
     * @param value Value to set for the openRate property.
     */
    public void setOpenRate(@jakarta.annotation.Nullable final BroadcastReportOpenRate value) {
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
    public void setSingleZoneCount(@jakarta.annotation.Nullable final Integer value) {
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
     * Sets the status property value. Lifecycle status
     * @param value Value to set for the status property.
     */
    public void setStatus(@jakarta.annotation.Nullable final BroadcastStatus value) {
        this.backingStore.set("status", value);
    }
    /**
     * Sets the undeliveredCount property value. Messages the provider reported undelivered (an SMS the carrier could not deliver), read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @param value Value to set for the undeliveredCount property.
     */
    public void setUndeliveredCount(@jakarta.annotation.Nullable final Integer value) {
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
}
