<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A broadcast of any Channel, as the list, its shared read and every operation every Channel sharesanswer it (ADR 0210): its Channel, its lifecycle and the figures every Channel reports, withoutits content, which `GET /<channel>-broadcasts/{broadcastId}` answers.
*/
class BroadcastSummary implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BroadcastSummary and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BroadcastSummary
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BroadcastSummary {
        return new BroadcastSummary();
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
     * Gets the archivedAt property value. When the broadcast was archived; null while it is kept. An archived broadcast is read-only until it is unarchived.
     * @return Timestamp|null
    */
    public function getArchivedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('archivedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'archivedAt'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel the broadcast sends on, fixed when it was created
     * @return BroadcastChannel|null
    */
    public function getChannel(): ?BroadcastChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof BroadcastChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the createdAt property value. Creation timestamp
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * Gets the failedAt property value. When the broadcast failed
     * @return Timestamp|null
    */
    public function getFailedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('failedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'failedAt'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'archivedAt' => fn(ParseNode $n) => $o->setArchivedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(BroadcastChannel::class)),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'failedAt' => fn(ParseNode $n) => $o->setFailedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'holdReason' => fn(ParseNode $n) => $o->setHoldReason($n->getEnumValue(HoldReason::class)),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'recipients' => fn(ParseNode $n) => $o->setRecipients($n->getIntegerValue()),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'schedule' => fn(ParseNode $n) => $o->setSchedule($n->getObjectValue([BroadcastSchedule::class, 'createFromDiscriminatorValue'])),
            'segment' => fn(ParseNode $n) => $o->setSegment($n->getObjectValue([SegmentRef::class, 'createFromDiscriminatorValue'])),
            'segmentVersion' => fn(ParseNode $n) => $o->setSegmentVersion($n->getObjectValue([VersionNumber::class, 'createFromDiscriminatorValue'])),
            'sendState' => fn(ParseNode $n) => $o->setSendState($n->getEnumValue(BroadcastSendState::class)),
            'sentAt' => fn(ParseNode $n) => $o->setSentAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'stats' => fn(ParseNode $n) => $o->setStats($n->getObjectValue([BroadcastFigures::class, 'createFromDiscriminatorValue'])),
            'topicId' => fn(ParseNode $n) => $o->setTopicId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'unsent' => fn(ParseNode $n) => $o->setUnsent($n->getIntegerValue()),
            'updatedAt' => fn(ParseNode $n) => $o->setUpdatedAt($n->getDateTimeValue()),
        ];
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
     * Gets the id property value. Unique identifier
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the name property value. Internal broadcast name
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the recipients property value. The recipients the broadcast would take at the moment it was scheduled: its audience's contacts with a destination on its Channel that is neither suppressed nor unsubscribed (ADR 0149). Answered by Schedule only. It is the count at Schedule, not a promise: recipients are resolved at send time from the pinned segment version (ADR 0316).
     * @return int|null
    */
    public function getRecipients(): ?int {
        $val = $this->getBackingStore()->get('recipients');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recipients'");
    }

    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119): an update, a change of its segment and Schedule name it
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Gets the schedule property value. When the broadcast is scheduled to send, or null while it is not scheduled
     * @return BroadcastSchedule|null
    */
    public function getSchedule(): ?BroadcastSchedule {
        $val = $this->getBackingStore()->get('schedule');
        if (is_null($val) || $val instanceof BroadcastSchedule) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'schedule'");
    }

    /**
     * Gets the segment property value. Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). Once the broadcast leaves draft it pins the segment's latest version (`segmentVersion`), which its recipients are resolved from. The name is the segment's own, current one (ADR 0316): a rename shows at once.
     * @return SegmentRef|null
    */
    public function getSegment(): ?SegmentRef {
        $val = $this->getBackingStore()->get('segment');
        if (is_null($val) || $val instanceof SegmentRef) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segment'");
    }

    /**
     * Gets the segmentVersion property value. The version of its segment the broadcast pinned when it was last scheduled or sent (ADR 0316): its recipients are resolved from that version's condition, so a later edit of the segment changes nothing for it. Null on a draft, which follows the segment's latest version; Unschedule and Cancel to draft drop the pin, and Schedule again, on a scheduled broadcast too, pins the then latest one
     * @return VersionNumber|null
    */
    public function getSegmentVersion(): ?VersionNumber {
        $val = $this->getBackingStore()->get('segmentVersion');
        if (is_null($val) || $val instanceof VersionNumber) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segmentVersion'");
    }

    /**
     * Gets the sendState property value. Where the broadcast is in its sending. Broadcasts created here are always drafts.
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
     * Gets the sentAt property value. When the broadcast finished sending
     * @return Timestamp|null
    */
    public function getSentAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('sentAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sentAt'");
    }

    /**
     * Gets the stats property value. The delivery figures every Channel reports; the report adds the rest
     * @return BroadcastFigures|null
    */
    public function getStats(): ?BroadcastFigures {
        $val = $this->getBackingStore()->get('stats');
        if (is_null($val) || $val instanceof BroadcastFigures) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'stats'");
    }

    /**
     * Gets the topicId property value. The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast's email with an opt-out of all broadcasts, and the broadcast's unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content.
     * @return EntityId|null
    */
    public function getTopicId(): ?EntityId {
        $val = $this->getBackingStore()->get('topicId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'topicId'");
    }

    /**
     * Gets the unsent property value. The recipients Cancel left unsent: those with no message when it landed (ADR 0150). A message already handed to the provider goes out and is not counted. Answered by Cancel only.
     * @return int|null
    */
    public function getUnsent(): ?int {
        $val = $this->getBackingStore()->get('unsent');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsent'");
    }

    /**
     * Gets the updatedAt property value. Last update timestamp
     * @return DateTime|null
    */
    public function getUpdatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('updatedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updatedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('archivedAt', $this->getArchivedAt());
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('failedAt', $this->getFailedAt());
        $writer->writeEnumValue('holdReason', $this->getHoldReason());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeIntegerValue('recipients', $this->getRecipients());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeObjectValue('schedule', $this->getSchedule());
        $writer->writeObjectValue('segment', $this->getSegment());
        $writer->writeObjectValue('segmentVersion', $this->getSegmentVersion());
        $writer->writeEnumValue('sendState', $this->getSendState());
        $writer->writeObjectValue('sentAt', $this->getSentAt());
        $writer->writeObjectValue('stats', $this->getStats());
        $writer->writeObjectValue('topicId', $this->getTopicId());
        $writer->writeIntegerValue('unsent', $this->getUnsent());
        $writer->writeDateTimeValue('updatedAt', $this->getUpdatedAt());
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
     * Sets the archivedAt property value. When the broadcast was archived; null while it is kept. An archived broadcast is read-only until it is unarchived.
     * @param Timestamp|null $value Value to set for the archivedAt property.
    */
    public function setArchivedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('archivedAt', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel the broadcast sends on, fixed when it was created
     * @param BroadcastChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?BroadcastChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the failedAt property value. When the broadcast failed
     * @param Timestamp|null $value Value to set for the failedAt property.
    */
    public function setFailedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('failedAt', $value);
    }

    /**
     * Sets the holdReason property value. Why sending is currently held, when it is
     * @param HoldReason|null $value Value to set for the holdReason property.
    */
    public function setHoldReason(?HoldReason $value): void {
        $this->getBackingStore()->set('holdReason', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the name property value. Internal broadcast name
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the recipients property value. The recipients the broadcast would take at the moment it was scheduled: its audience's contacts with a destination on its Channel that is neither suppressed nor unsubscribed (ADR 0149). Answered by Schedule only. It is the count at Schedule, not a promise: recipients are resolved at send time from the pinned segment version (ADR 0316).
     * @param int|null $value Value to set for the recipients property.
    */
    public function setRecipients(?int $value): void {
        $this->getBackingStore()->set('recipients', $value);
    }

    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119): an update, a change of its segment and Schedule name it
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the schedule property value. When the broadcast is scheduled to send, or null while it is not scheduled
     * @param BroadcastSchedule|null $value Value to set for the schedule property.
    */
    public function setSchedule(?BroadcastSchedule $value): void {
        $this->getBackingStore()->set('schedule', $value);
    }

    /**
     * Sets the segment property value. Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). Once the broadcast leaves draft it pins the segment's latest version (`segmentVersion`), which its recipients are resolved from. The name is the segment's own, current one (ADR 0316): a rename shows at once.
     * @param SegmentRef|null $value Value to set for the segment property.
    */
    public function setSegment(?SegmentRef $value): void {
        $this->getBackingStore()->set('segment', $value);
    }

    /**
     * Sets the segmentVersion property value. The version of its segment the broadcast pinned when it was last scheduled or sent (ADR 0316): its recipients are resolved from that version's condition, so a later edit of the segment changes nothing for it. Null on a draft, which follows the segment's latest version; Unschedule and Cancel to draft drop the pin, and Schedule again, on a scheduled broadcast too, pins the then latest one
     * @param VersionNumber|null $value Value to set for the segmentVersion property.
    */
    public function setSegmentVersion(?VersionNumber $value): void {
        $this->getBackingStore()->set('segmentVersion', $value);
    }

    /**
     * Sets the sendState property value. Where the broadcast is in its sending. Broadcasts created here are always drafts.
     * @param BroadcastSendState|null $value Value to set for the sendState property.
    */
    public function setSendState(?BroadcastSendState $value): void {
        $this->getBackingStore()->set('sendState', $value);
    }

    /**
     * Sets the sentAt property value. When the broadcast finished sending
     * @param Timestamp|null $value Value to set for the sentAt property.
    */
    public function setSentAt(?Timestamp $value): void {
        $this->getBackingStore()->set('sentAt', $value);
    }

    /**
     * Sets the stats property value. The delivery figures every Channel reports; the report adds the rest
     * @param BroadcastFigures|null $value Value to set for the stats property.
    */
    public function setStats(?BroadcastFigures $value): void {
        $this->getBackingStore()->set('stats', $value);
    }

    /**
     * Sets the topicId property value. The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast's email with an opt-out of all broadcasts, and the broadcast's unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content.
     * @param EntityId|null $value Value to set for the topicId property.
    */
    public function setTopicId(?EntityId $value): void {
        $this->getBackingStore()->set('topicId', $value);
    }

    /**
     * Sets the unsent property value. The recipients Cancel left unsent: those with no message when it landed (ADR 0150). A message already handed to the provider goes out and is not counted. Answered by Cancel only.
     * @param int|null $value Value to set for the unsent property.
    */
    public function setUnsent(?int $value): void {
        $this->getBackingStore()->set('unsent', $value);
    }

    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param DateTime|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

}
