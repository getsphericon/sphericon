<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Delivery report of a broadcast, per Channel (ADR 0080). A figure the broadcast's Channel doesnot report is null, never zero: Telegram reports no delivered, opened, bounced or complainedcount and so no open rate; SMS reports delivered and undelivered, and no opened, bounced orcomplained count or open rate; only SMS reports undelivered.
*/
class BroadcastReport implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BroadcastReport and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BroadcastReport
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BroadcastReport {
        return new BroadcastReport();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the bouncedCount property value. Messages the provider reported bounced, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @return BroadcastReport_bouncedCount|null
    */
    public function getBouncedCount(): ?BroadcastReport_bouncedCount {
        $val = $this->getBackingStore()->get('bouncedCount');
        if (is_null($val) || $val instanceof BroadcastReport_bouncedCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bouncedCount'");
    }

    /**
     * Gets the cancelledCount property value. Recipients a Cancel left unsent: no message was created for them (ADR 0150). Zero unless the broadcast is cancelled.
     * @return int|null
    */
    public function getCancelledCount(): ?int {
        $val = $this->getBackingStore()->get('cancelledCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'cancelledCount'");
    }

    /**
     * Gets the capturedCount property value. Messages that went through a Test inbox: captured, not delivered; they count as delivered too. Null off email.
     * @return BroadcastReport_capturedCount|null
    */
    public function getCapturedCount(): ?BroadcastReport_capturedCount {
        $val = $this->getBackingStore()->get('capturedCount');
        if (is_null($val) || $val instanceof BroadcastReport_capturedCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'capturedCount'");
    }

    /**
     * Gets the clickedCount property value. Tracked messages that were clicked
     * @return int|null
    */
    public function getClickedCount(): ?int {
        $val = $this->getBackingStore()->get('clickedCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clickedCount'");
    }

    /**
     * Gets the clickRate property value. Unique clicks ÷ tracked messages sent (0-1)
     * @return float|null
    */
    public function getClickRate(): ?float {
        $val = $this->getBackingStore()->get('clickRate');
        if (is_null($val) || is_float($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clickRate'");
    }

    /**
     * Gets the complainedCount property value. Messages a recipient complained about, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @return BroadcastReport_complainedCount|null
    */
    public function getComplainedCount(): ?BroadcastReport_complainedCount {
        $val = $this->getBackingStore()->get('complainedCount');
        if (is_null($val) || $val instanceof BroadcastReport_complainedCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'complainedCount'");
    }

    /**
     * Gets the deliveredCount property value. Messages the provider reported delivered, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @return BroadcastReport_deliveredCount|null
    */
    public function getDeliveredCount(): ?BroadcastReport_deliveredCount {
        $val = $this->getBackingStore()->get('deliveredCount');
        if (is_null($val) || $val instanceof BroadcastReport_deliveredCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deliveredCount'");
    }

    /**
     * Gets the failedCount property value. Messages that failed to send
     * @return int|null
    */
    public function getFailedCount(): ?int {
        $val = $this->getBackingStore()->get('failedCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'failedCount'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'bouncedCount' => fn(ParseNode $n) => $o->setBouncedCount($n->getObjectValue([BroadcastReport_bouncedCount::class, 'createFromDiscriminatorValue'])),
            'cancelledCount' => fn(ParseNode $n) => $o->setCancelledCount($n->getIntegerValue()),
            'capturedCount' => fn(ParseNode $n) => $o->setCapturedCount($n->getObjectValue([BroadcastReport_capturedCount::class, 'createFromDiscriminatorValue'])),
            'clickedCount' => fn(ParseNode $n) => $o->setClickedCount($n->getIntegerValue()),
            'clickRate' => fn(ParseNode $n) => $o->setClickRate($n->getFloatValue()),
            'complainedCount' => fn(ParseNode $n) => $o->setComplainedCount($n->getObjectValue([BroadcastReport_complainedCount::class, 'createFromDiscriminatorValue'])),
            'deliveredCount' => fn(ParseNode $n) => $o->setDeliveredCount($n->getObjectValue([BroadcastReport_deliveredCount::class, 'createFromDiscriminatorValue'])),
            'failedCount' => fn(ParseNode $n) => $o->setFailedCount($n->getIntegerValue()),
            'firstDueAt' => fn(ParseNode $n) => $o->setFirstDueAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'holdReason' => fn(ParseNode $n) => $o->setHoldReason($n->getEnumValue(HoldReason::class)),
            'lastDueAt' => fn(ParseNode $n) => $o->setLastDueAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'machineOpenedCount' => fn(ParseNode $n) => $o->setMachineOpenedCount($n->getObjectValue([OpenCount::class, 'createFromDiscriminatorValue'])),
            'mailboxProviders' => fn(ParseNode $n) => $o->setMailboxProviders($n->getCollectionOfObjectValues([MailboxProviderFigures::class, 'createFromDiscriminatorValue'])),
            'notYetDueCount' => fn(ParseNode $n) => $o->setNotYetDueCount($n->getIntegerValue()),
            'openedCount' => fn(ParseNode $n) => $o->setOpenedCount($n->getObjectValue([OpenCount::class, 'createFromDiscriminatorValue'])),
            'openRate' => fn(ParseNode $n) => $o->setOpenRate($n->getObjectValue([OpenRate::class, 'createFromDiscriminatorValue'])),
            'pendingCount' => fn(ParseNode $n) => $o->setPendingCount($n->getIntegerValue()),
            'recipientsTotal' => fn(ParseNode $n) => $o->setRecipientsTotal($n->getIntegerValue()),
            'revenue' => fn(ParseNode $n) => $o->setRevenue($n->getObjectValue([MessageRevenue::class, 'createFromDiscriminatorValue'])),
            'revenuePerRecipient' => fn(ParseNode $n) => $o->setRevenuePerRecipient($n->getObjectValue([RevenuePerRecipient::class, 'createFromDiscriminatorValue'])),
            'sendState' => fn(ParseNode $n) => $o->setSendState($n->getEnumValue(BroadcastSendState::class)),
            'sentCount' => fn(ParseNode $n) => $o->setSentCount($n->getIntegerValue()),
            'singleZoneCount' => fn(ParseNode $n) => $o->setSingleZoneCount($n->getObjectValue([BroadcastReport_singleZoneCount::class, 'createFromDiscriminatorValue'])),
            'skippedByReason' => fn(ParseNode $n) => $o->setSkippedByReason($n->getCollectionOfObjectValues([SkippedReasonCount::class, 'createFromDiscriminatorValue'])),
            'skippedCount' => fn(ParseNode $n) => $o->setSkippedCount($n->getIntegerValue()),
            'unconfirmedCount' => fn(ParseNode $n) => $o->setUnconfirmedCount($n->getIntegerValue()),
            'undeliveredCount' => fn(ParseNode $n) => $o->setUndeliveredCount($n->getObjectValue([BroadcastReport_undeliveredCount::class, 'createFromDiscriminatorValue'])),
            'unsubscribedCount' => fn(ParseNode $n) => $o->setUnsubscribedCount($n->getIntegerValue()),
            'untrackedCount' => fn(ParseNode $n) => $o->setUntrackedCount($n->getIntegerValue()),
            'waitingByCause' => fn(ParseNode $n) => $o->setWaitingByCause($n->getCollectionOfObjectValues([DeferralCauseCount::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the firstDueAt property value. When the first recipient is due, the first due moment of the broadcast; null unless a local-time broadcast has been frozen
     * @return Timestamp|null
    */
    public function getFirstDueAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('firstDueAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'firstDueAt'");
    }

    /**
     * Gets the holdReason property value. Why sending is currently held, when it is
     * @return HoldReason|null
    */
    public function getHoldReason(): ?HoldReason {
        $val = $this->getBackingStore()->get('holdReason');
        if (is_null($val) || $val instanceof HoldReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'holdReason'");
    }

    /**
     * Gets the lastDueAt property value. When the last recipient is due; null unless a local-time broadcast has been frozen
     * @return Timestamp|null
    */
    public function getLastDueAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('lastDueAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lastDueAt'");
    }

    /**
     * Gets the machineOpenedCount property value. Distinct tracked messages opened by a machine; null only on a Channel that does not report opens
     * @return OpenCount|null
    */
    public function getMachineOpenedCount(): ?OpenCount {
        $val = $this->getBackingStore()->get('machineOpenedCount');
        if (is_null($val) || $val instanceof OpenCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'machineOpenedCount'");
    }

    /**
     * Gets the mailboxProviders property value. The email messages sent, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table's order, other last, then the row of the domains not yet looked up; the rows add up to the sent, delivered, bounced, complained and clicked counts. Read from the messages at any age (ADR 0215); null off email.
     * @return array<MailboxProviderFigures>|null
    */
    public function getMailboxProviders(): ?array {
        $val = $this->getBackingStore()->get('mailboxProviders');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, MailboxProviderFigures::class);
            /** @var array<MailboxProviderFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'mailboxProviders'");
    }

    /**
     * Gets the notYetDueCount property value. The pending recipients whose due moment is still ahead; 0 unless the broadcast is sending under a local-time schedule
     * @return int|null
    */
    public function getNotYetDueCount(): ?int {
        $val = $this->getBackingStore()->get('notYetDueCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'notYetDueCount'");
    }

    /**
     * Gets the openedCount property value. Tracked messages that were opened; null on a Channel that cannot tell
     * @return OpenCount|null
    */
    public function getOpenedCount(): ?OpenCount {
        $val = $this->getBackingStore()->get('openedCount');
        if (is_null($val) || $val instanceof OpenCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'openedCount'");
    }

    /**
     * Gets the openRate property value. Unique opens ÷ tracked messages sent (0-1); null on a Channel that reports no opens
     * @return OpenRate|null
    */
    public function getOpenRate(): ?OpenRate {
        $val = $this->getBackingStore()->get('openRate');
        if (is_null($val) || $val instanceof OpenRate) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'openRate'");
    }

    /**
     * Gets the pendingCount property value. Recipients whose send has not ended yet; none on a cancelled broadcast but a message already handed over
     * @return int|null
    */
    public function getPendingCount(): ?int {
        $val = $this->getBackingStore()->get('pendingCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'pendingCount'");
    }

    /**
     * Gets the recipientsTotal property value. Recipients the broadcast targets
     * @return int|null
    */
    public function getRecipientsTotal(): ?int {
        $val = $this->getBackingStore()->get('recipientsTotal');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recipientsTotal'");
    }

    /**
     * Gets the revenue property value. Orders credited to the broadcast and their net revenue (ADR 0064)
     * @return MessageRevenue|null
    */
    public function getRevenue(): ?MessageRevenue {
        $val = $this->getBackingStore()->get('revenue');
        if (is_null($val) || $val instanceof MessageRevenue) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revenue'");
    }

    /**
     * Gets the revenuePerRecipient property value. The broadcast's attributed revenue over its tracked messages (ADR 0191), untracked messages excluded; not revenue per Contact
     * @return RevenuePerRecipient|null
    */
    public function getRevenuePerRecipient(): ?RevenuePerRecipient {
        $val = $this->getBackingStore()->get('revenuePerRecipient');
        if (is_null($val) || $val instanceof RevenuePerRecipient) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revenuePerRecipient'");
    }

    /**
     * Gets the sendState property value. Where the broadcast is in its sending
     * @return BroadcastSendState|null
    */
    public function getSendState(): ?BroadcastSendState {
        $val = $this->getBackingStore()->get('sendState');
        if (is_null($val) || $val instanceof BroadcastSendState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendState'");
    }

    /**
     * Gets the sentCount property value. Messages handed to the provider
     * @return int|null
    */
    public function getSentCount(): ?int {
        $val = $this->getBackingStore()->get('sentCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sentCount'");
    }

    /**
     * Gets the singleZoneCount property value. Messages sent whose Sending window judged them by a single time zone (ADR 0134): the recipient could be in one zone only, so the window held exactly to its hours; null on a Channel with no Sending window
     * @return BroadcastReport_singleZoneCount|null
    */
    public function getSingleZoneCount(): ?BroadcastReport_singleZoneCount {
        $val = $this->getBackingStore()->get('singleZoneCount');
        if (is_null($val) || $val instanceof BroadcastReport_singleZoneCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'singleZoneCount'");
    }

    /**
     * Gets the skippedByReason property value. The skipped recipients by Skipped reason (ADR 0178): every reason of the closed list in its order, one none was skipped for at zero; they add up to `skippedCount`
     * @return array<SkippedReasonCount>|null
    */
    public function getSkippedByReason(): ?array {
        $val = $this->getBackingStore()->get('skippedByReason');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, SkippedReasonCount::class);
            /** @var array<SkippedReasonCount>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skippedByReason'");
    }

    /**
     * Gets the skippedCount property value. Recipients skipped at send time (no destination any more, unsubscribed or suppressed after planning)
     * @return int|null
    */
    public function getSkippedCount(): ?int {
        $val = $this->getBackingStore()->get('skippedCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skippedCount'");
    }

    /**
     * Gets the unconfirmedCount property value. Messages handed to the provider whose answer never came (ADR 0245): they may or may not have gone out, and are never sent again. Not in `sentCount`
     * @return int|null
    */
    public function getUnconfirmedCount(): ?int {
        $val = $this->getBackingStore()->get('unconfirmedCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unconfirmedCount'");
    }

    /**
     * Gets the undeliveredCount property value. Messages the provider reported undelivered (an SMS the carrier could not deliver), read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @return BroadcastReport_undeliveredCount|null
    */
    public function getUndeliveredCount(): ?BroadcastReport_undeliveredCount {
        $val = $this->getBackingStore()->get('undeliveredCount');
        if (is_null($val) || $val instanceof BroadcastReport_undeliveredCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'undeliveredCount'");
    }

    /**
     * Gets the unsubscribedCount property value. Recipients that unsubscribed via this broadcast
     * @return int|null
    */
    public function getUnsubscribedCount(): ?int {
        $val = $this->getBackingStore()->get('unsubscribedCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsubscribedCount'");
    }

    /**
     * Gets the untrackedCount property value. Messages sent that are not tracked: sent untracked, or whose tracking was withdrawn since (ADR 0120). They count in no open or click figure, and the tracked messages are the sent count less these.
     * @return int|null
    */
    public function getUntrackedCount(): ?int {
        $val = $this->getBackingStore()->get('untrackedCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'untrackedCount'");
    }

    /**
     * Gets the waitingByCause property value. The pending recipients whose send waits now, by the cause of its latest Deferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero; all zero once the broadcast is no longer sending
     * @return array<DeferralCauseCount>|null
    */
    public function getWaitingByCause(): ?array {
        $val = $this->getBackingStore()->get('waitingByCause');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, DeferralCauseCount::class);
            /** @var array<DeferralCauseCount>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitingByCause'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('bouncedCount', $this->getBouncedCount());
        $writer->writeIntegerValue('cancelledCount', $this->getCancelledCount());
        $writer->writeObjectValue('capturedCount', $this->getCapturedCount());
        $writer->writeIntegerValue('clickedCount', $this->getClickedCount());
        $writer->writeFloatValue('clickRate', $this->getClickRate());
        $writer->writeObjectValue('complainedCount', $this->getComplainedCount());
        $writer->writeObjectValue('deliveredCount', $this->getDeliveredCount());
        $writer->writeIntegerValue('failedCount', $this->getFailedCount());
        $writer->writeObjectValue('firstDueAt', $this->getFirstDueAt());
        $writer->writeEnumValue('holdReason', $this->getHoldReason());
        $writer->writeObjectValue('lastDueAt', $this->getLastDueAt());
        $writer->writeObjectValue('machineOpenedCount', $this->getMachineOpenedCount());
        $writer->writeCollectionOfObjectValues('mailboxProviders', $this->getMailboxProviders());
        $writer->writeIntegerValue('notYetDueCount', $this->getNotYetDueCount());
        $writer->writeObjectValue('openedCount', $this->getOpenedCount());
        $writer->writeObjectValue('openRate', $this->getOpenRate());
        $writer->writeIntegerValue('pendingCount', $this->getPendingCount());
        $writer->writeIntegerValue('recipientsTotal', $this->getRecipientsTotal());
        $writer->writeObjectValue('revenue', $this->getRevenue());
        $writer->writeObjectValue('revenuePerRecipient', $this->getRevenuePerRecipient());
        $writer->writeEnumValue('sendState', $this->getSendState());
        $writer->writeIntegerValue('sentCount', $this->getSentCount());
        $writer->writeObjectValue('singleZoneCount', $this->getSingleZoneCount());
        $writer->writeCollectionOfObjectValues('skippedByReason', $this->getSkippedByReason());
        $writer->writeIntegerValue('skippedCount', $this->getSkippedCount());
        $writer->writeIntegerValue('unconfirmedCount', $this->getUnconfirmedCount());
        $writer->writeObjectValue('undeliveredCount', $this->getUndeliveredCount());
        $writer->writeIntegerValue('unsubscribedCount', $this->getUnsubscribedCount());
        $writer->writeIntegerValue('untrackedCount', $this->getUntrackedCount());
        $writer->writeCollectionOfObjectValues('waitingByCause', $this->getWaitingByCause());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the bouncedCount property value. Messages the provider reported bounced, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @param BroadcastReport_bouncedCount|null $value Value to set for the bouncedCount property.
    */
    public function setBouncedCount(?BroadcastReport_bouncedCount $value): void {
        $this->getBackingStore()->set('bouncedCount', $value);
    }

    /**
     * Sets the cancelledCount property value. Recipients a Cancel left unsent: no message was created for them (ADR 0150). Zero unless the broadcast is cancelled.
     * @param int|null $value Value to set for the cancelledCount property.
    */
    public function setCancelledCount(?int $value): void {
        $this->getBackingStore()->set('cancelledCount', $value);
    }

    /**
     * Sets the capturedCount property value. Messages that went through a Test inbox: captured, not delivered; they count as delivered too. Null off email.
     * @param BroadcastReport_capturedCount|null $value Value to set for the capturedCount property.
    */
    public function setCapturedCount(?BroadcastReport_capturedCount $value): void {
        $this->getBackingStore()->set('capturedCount', $value);
    }

    /**
     * Sets the clickedCount property value. Tracked messages that were clicked
     * @param int|null $value Value to set for the clickedCount property.
    */
    public function setClickedCount(?int $value): void {
        $this->getBackingStore()->set('clickedCount', $value);
    }

    /**
     * Sets the clickRate property value. Unique clicks ÷ tracked messages sent (0-1)
     * @param float|null $value Value to set for the clickRate property.
    */
    public function setClickRate(?float $value): void {
        $this->getBackingStore()->set('clickRate', $value);
    }

    /**
     * Sets the complainedCount property value. Messages a recipient complained about, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @param BroadcastReport_complainedCount|null $value Value to set for the complainedCount property.
    */
    public function setComplainedCount(?BroadcastReport_complainedCount $value): void {
        $this->getBackingStore()->set('complainedCount', $value);
    }

    /**
     * Sets the deliveredCount property value. Messages the provider reported delivered, read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @param BroadcastReport_deliveredCount|null $value Value to set for the deliveredCount property.
    */
    public function setDeliveredCount(?BroadcastReport_deliveredCount $value): void {
        $this->getBackingStore()->set('deliveredCount', $value);
    }

    /**
     * Sets the failedCount property value. Messages that failed to send
     * @param int|null $value Value to set for the failedCount property.
    */
    public function setFailedCount(?int $value): void {
        $this->getBackingStore()->set('failedCount', $value);
    }

    /**
     * Sets the firstDueAt property value. When the first recipient is due, the first due moment of the broadcast; null unless a local-time broadcast has been frozen
     * @param Timestamp|null $value Value to set for the firstDueAt property.
    */
    public function setFirstDueAt(?Timestamp $value): void {
        $this->getBackingStore()->set('firstDueAt', $value);
    }

    /**
     * Sets the holdReason property value. Why sending is currently held, when it is
     * @param HoldReason|null $value Value to set for the holdReason property.
    */
    public function setHoldReason(?HoldReason $value): void {
        $this->getBackingStore()->set('holdReason', $value);
    }

    /**
     * Sets the lastDueAt property value. When the last recipient is due; null unless a local-time broadcast has been frozen
     * @param Timestamp|null $value Value to set for the lastDueAt property.
    */
    public function setLastDueAt(?Timestamp $value): void {
        $this->getBackingStore()->set('lastDueAt', $value);
    }

    /**
     * Sets the machineOpenedCount property value. Distinct tracked messages opened by a machine; null only on a Channel that does not report opens
     * @param OpenCount|null $value Value to set for the machineOpenedCount property.
    */
    public function setMachineOpenedCount(?OpenCount $value): void {
        $this->getBackingStore()->set('machineOpenedCount', $value);
    }

    /**
     * Sets the mailboxProviders property value. The email messages sent, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table's order, other last, then the row of the domains not yet looked up; the rows add up to the sent, delivered, bounced, complained and clicked counts. Read from the messages at any age (ADR 0215); null off email.
     * @param array<MailboxProviderFigures>|null $value Value to set for the mailboxProviders property.
    */
    public function setMailboxProviders(?array $value): void {
        $this->getBackingStore()->set('mailboxProviders', $value);
    }

    /**
     * Sets the notYetDueCount property value. The pending recipients whose due moment is still ahead; 0 unless the broadcast is sending under a local-time schedule
     * @param int|null $value Value to set for the notYetDueCount property.
    */
    public function setNotYetDueCount(?int $value): void {
        $this->getBackingStore()->set('notYetDueCount', $value);
    }

    /**
     * Sets the openedCount property value. Tracked messages that were opened; null on a Channel that cannot tell
     * @param OpenCount|null $value Value to set for the openedCount property.
    */
    public function setOpenedCount(?OpenCount $value): void {
        $this->getBackingStore()->set('openedCount', $value);
    }

    /**
     * Sets the openRate property value. Unique opens ÷ tracked messages sent (0-1); null on a Channel that reports no opens
     * @param OpenRate|null $value Value to set for the openRate property.
    */
    public function setOpenRate(?OpenRate $value): void {
        $this->getBackingStore()->set('openRate', $value);
    }

    /**
     * Sets the pendingCount property value. Recipients whose send has not ended yet; none on a cancelled broadcast but a message already handed over
     * @param int|null $value Value to set for the pendingCount property.
    */
    public function setPendingCount(?int $value): void {
        $this->getBackingStore()->set('pendingCount', $value);
    }

    /**
     * Sets the recipientsTotal property value. Recipients the broadcast targets
     * @param int|null $value Value to set for the recipientsTotal property.
    */
    public function setRecipientsTotal(?int $value): void {
        $this->getBackingStore()->set('recipientsTotal', $value);
    }

    /**
     * Sets the revenue property value. Orders credited to the broadcast and their net revenue (ADR 0064)
     * @param MessageRevenue|null $value Value to set for the revenue property.
    */
    public function setRevenue(?MessageRevenue $value): void {
        $this->getBackingStore()->set('revenue', $value);
    }

    /**
     * Sets the revenuePerRecipient property value. The broadcast's attributed revenue over its tracked messages (ADR 0191), untracked messages excluded; not revenue per Contact
     * @param RevenuePerRecipient|null $value Value to set for the revenuePerRecipient property.
    */
    public function setRevenuePerRecipient(?RevenuePerRecipient $value): void {
        $this->getBackingStore()->set('revenuePerRecipient', $value);
    }

    /**
     * Sets the sendState property value. Where the broadcast is in its sending
     * @param BroadcastSendState|null $value Value to set for the sendState property.
    */
    public function setSendState(?BroadcastSendState $value): void {
        $this->getBackingStore()->set('sendState', $value);
    }

    /**
     * Sets the sentCount property value. Messages handed to the provider
     * @param int|null $value Value to set for the sentCount property.
    */
    public function setSentCount(?int $value): void {
        $this->getBackingStore()->set('sentCount', $value);
    }

    /**
     * Sets the singleZoneCount property value. Messages sent whose Sending window judged them by a single time zone (ADR 0134): the recipient could be in one zone only, so the window held exactly to its hours; null on a Channel with no Sending window
     * @param BroadcastReport_singleZoneCount|null $value Value to set for the singleZoneCount property.
    */
    public function setSingleZoneCount(?BroadcastReport_singleZoneCount $value): void {
        $this->getBackingStore()->set('singleZoneCount', $value);
    }

    /**
     * Sets the skippedByReason property value. The skipped recipients by Skipped reason (ADR 0178): every reason of the closed list in its order, one none was skipped for at zero; they add up to `skippedCount`
     * @param array<SkippedReasonCount>|null $value Value to set for the skippedByReason property.
    */
    public function setSkippedByReason(?array $value): void {
        $this->getBackingStore()->set('skippedByReason', $value);
    }

    /**
     * Sets the skippedCount property value. Recipients skipped at send time (no destination any more, unsubscribed or suppressed after planning)
     * @param int|null $value Value to set for the skippedCount property.
    */
    public function setSkippedCount(?int $value): void {
        $this->getBackingStore()->set('skippedCount', $value);
    }

    /**
     * Sets the unconfirmedCount property value. Messages handed to the provider whose answer never came (ADR 0245): they may or may not have gone out, and are never sent again. Not in `sentCount`
     * @param int|null $value Value to set for the unconfirmedCount property.
    */
    public function setUnconfirmedCount(?int $value): void {
        $this->getBackingStore()->set('unconfirmedCount', $value);
    }

    /**
     * Sets the undeliveredCount property value. Messages the provider reported undelivered (an SMS the carrier could not deliver), read from the delivery result stamped on each message; null on a Channel whose provider reports none
     * @param BroadcastReport_undeliveredCount|null $value Value to set for the undeliveredCount property.
    */
    public function setUndeliveredCount(?BroadcastReport_undeliveredCount $value): void {
        $this->getBackingStore()->set('undeliveredCount', $value);
    }

    /**
     * Sets the unsubscribedCount property value. Recipients that unsubscribed via this broadcast
     * @param int|null $value Value to set for the unsubscribedCount property.
    */
    public function setUnsubscribedCount(?int $value): void {
        $this->getBackingStore()->set('unsubscribedCount', $value);
    }

    /**
     * Sets the untrackedCount property value. Messages sent that are not tracked: sent untracked, or whose tracking was withdrawn since (ADR 0120). They count in no open or click figure, and the tracked messages are the sent count less these.
     * @param int|null $value Value to set for the untrackedCount property.
    */
    public function setUntrackedCount(?int $value): void {
        $this->getBackingStore()->set('untrackedCount', $value);
    }

    /**
     * Sets the waitingByCause property value. The pending recipients whose send waits now, by the cause of its latest Deferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero; all zero once the broadcast is no longer sending
     * @param array<DeferralCauseCount>|null $value Value to set for the waitingByCause property.
    */
    public function setWaitingByCause(?array $value): void {
        $this->getBackingStore()->set('waitingByCause', $value);
    }

}
