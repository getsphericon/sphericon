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
 * A Telegram broadcast
*/
class TelegramBroadcastResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TelegramBroadcastResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TelegramBroadcastResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TelegramBroadcastResource {
        return new TelegramBroadcastResource();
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
     * @return TelegramBroadcastResource_channel|null
    */
    public function getChannel(): ?TelegramBroadcastResource_channel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof TelegramBroadcastResource_channel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the content property value. What the broadcast says, in the shape of its Channel
     * @return TelegramBroadcastContent|null
    */
    public function getContent(): ?TelegramBroadcastContent {
        $val = $this->getBackingStore()->get('content');
        if (is_null($val) || $val instanceof TelegramBroadcastContent) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'content'");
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
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(TelegramBroadcastResource_channel::class)),
            'content' => fn(ParseNode $n) => $o->setContent($n->getObjectValue([TelegramBroadcastContent::class, 'createFromDiscriminatorValue'])),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'failedAt' => fn(ParseNode $n) => $o->setFailedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'schedule' => fn(ParseNode $n) => $o->setSchedule($n->getObjectValue([BroadcastSchedule::class, 'createFromDiscriminatorValue'])),
            'segmentId' => fn(ParseNode $n) => $o->setSegmentId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'segmentVersion' => fn(ParseNode $n) => $o->setSegmentVersion($n->getObjectValue([VersionNumber::class, 'createFromDiscriminatorValue'])),
            'sendState' => fn(ParseNode $n) => $o->setSendState($n->getEnumValue(BroadcastSendState::class)),
            'sentAt' => fn(ParseNode $n) => $o->setSentAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'topicId' => fn(ParseNode $n) => $o->setTopicId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'updatedAt' => fn(ParseNode $n) => $o->setUpdatedAt($n->getDateTimeValue()),
        ];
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
     * Gets the segmentId property value. Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). All contacts is a segment whose condition is empty. Once the broadcast leaves draft it pins the segment's latest version (`segmentVersion`), which its recipients are resolved from.
     * @return EntityId|null
    */
    public function getSegmentId(): ?EntityId {
        $val = $this->getBackingStore()->get('segmentId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segmentId'");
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
        $writer->writeObjectValue('content', $this->getContent());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('failedAt', $this->getFailedAt());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeObjectValue('schedule', $this->getSchedule());
        $writer->writeObjectValue('segmentId', $this->getSegmentId());
        $writer->writeObjectValue('segmentVersion', $this->getSegmentVersion());
        $writer->writeEnumValue('sendState', $this->getSendState());
        $writer->writeObjectValue('sentAt', $this->getSentAt());
        $writer->writeObjectValue('topicId', $this->getTopicId());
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
     * @param TelegramBroadcastResource_channel|null $value Value to set for the channel property.
    */
    public function setChannel(?TelegramBroadcastResource_channel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the content property value. What the broadcast says, in the shape of its Channel
     * @param TelegramBroadcastContent|null $value Value to set for the content property.
    */
    public function setContent(?TelegramBroadcastContent $value): void {
        $this->getBackingStore()->set('content', $value);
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
     * Sets the segmentId property value. Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). All contacts is a segment whose condition is empty. Once the broadcast leaves draft it pins the segment's latest version (`segmentVersion`), which its recipients are resolved from.
     * @param EntityId|null $value Value to set for the segmentId property.
    */
    public function setSegmentId(?EntityId $value): void {
        $this->getBackingStore()->set('segmentId', $value);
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
     * Sets the topicId property value. The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast's email with an opt-out of all broadcasts, and the broadcast's unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content.
     * @param EntityId|null $value Value to set for the topicId property.
    */
    public function setTopicId(?EntityId $value): void {
        $this->getBackingStore()->set('topicId', $value);
    }

    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param DateTime|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

}
