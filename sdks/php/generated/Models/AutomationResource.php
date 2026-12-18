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
 * An Automation: an event-triggered, ordered sequence of steps. Edits write a draft beside thelive version, and only publishing (a send-class operation) changes what it does. Createdautomations are always inactive, with the definition as their draft.
*/
class AutomationResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationResource {
        return new AutomationResource();
    }

    /**
     * Gets the activityState property value. Whether it acts: active enrolls Contacts, inactive enrolls nobody
     * @return AutomationActivityState|null
    */
    public function getActivityState(): ?AutomationActivityState {
        $val = $this->getBackingStore()->get('activityState');
        if (is_null($val) || $val instanceof AutomationActivityState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'activityState'");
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
     * Gets the archivedAt property value. When the automation was archived; null while it is kept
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
     * Gets the draft property value. Unpublished changes, the one version above live; null when there are none
     * @return AutomationVersion|null
    */
    public function getDraft(): ?AutomationVersion {
        $val = $this->getBackingStore()->get('draft');
        if (is_null($val) || $val instanceof AutomationVersion) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'draft'");
    }

    /**
     * Gets the ended property value. The enrollments Deactivate ended: those active when it landed, now `exited` (ADR 0212). Answered by Deactivate only.
     * @return int|null
    */
    public function getEnded(): ?int {
        $val = $this->getBackingStore()->get('ended');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'ended'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'activityState' => fn(ParseNode $n) => $o->setActivityState($n->getEnumValue(AutomationActivityState::class)),
            'archivedAt' => fn(ParseNode $n) => $o->setArchivedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'draft' => fn(ParseNode $n) => $o->setDraft($n->getObjectValue([AutomationVersion::class, 'createFromDiscriminatorValue'])),
            'ended' => fn(ParseNode $n) => $o->setEnded($n->getIntegerValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'live' => fn(ParseNode $n) => $o->setLive($n->getObjectValue([AutomationVersion::class, 'createFromDiscriminatorValue'])),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'publicName' => fn(ParseNode $n) => $o->setPublicName($n->getStringValue()),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'segmentObservation' => fn(ParseNode $n) => $o->setSegmentObservation($n->getObjectValue([SegmentObservation::class, 'createFromDiscriminatorValue'])),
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
     * Gets the live property value. What it does now: the version new enrollments begin on; null until first published
     * @return AutomationVersion|null
    */
    public function getLive(): ?AutomationVersion {
        $val = $this->getBackingStore()->get('live');
        if (is_null($val) || $val instanceof AutomationVersion) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'live'");
    }

    /**
     * Gets the name property value. Automation name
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
     * Gets the publicName property value. The name recipients see on their Preference page, or null when unset.
     * @return string|null
    */
    public function getPublicName(): ?string {
        $val = $this->getBackingStore()->get('publicName');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'publicName'");
    }

    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it in `If-Match`; it is the answer's `ETag`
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
     * Gets the segmentObservation property value. Observation progress and the most recent gap for a live Segment Trigger.
     * @return SegmentObservation|null
    */
    public function getSegmentObservation(): ?SegmentObservation {
        $val = $this->getBackingStore()->get('segmentObservation');
        if (is_null($val) || $val instanceof SegmentObservation) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segmentObservation'");
    }

    /**
     * Gets the topicId property value. The topic it belongs to (ADR 0276); null for none. It is fixed once a marketing message of the automation was sent.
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
        $writer->writeEnumValue('activityState', $this->getActivityState());
        $writer->writeObjectValue('archivedAt', $this->getArchivedAt());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('draft', $this->getDraft());
        $writer->writeIntegerValue('ended', $this->getEnded());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('live', $this->getLive());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeStringValue('publicName', $this->getPublicName());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeObjectValue('segmentObservation', $this->getSegmentObservation());
        $writer->writeObjectValue('topicId', $this->getTopicId());
        $writer->writeDateTimeValue('updatedAt', $this->getUpdatedAt());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the activityState property value. Whether it acts: active enrolls Contacts, inactive enrolls nobody
     * @param AutomationActivityState|null $value Value to set for the activityState property.
    */
    public function setActivityState(?AutomationActivityState $value): void {
        $this->getBackingStore()->set('activityState', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the archivedAt property value. When the automation was archived; null while it is kept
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
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the draft property value. Unpublished changes, the one version above live; null when there are none
     * @param AutomationVersion|null $value Value to set for the draft property.
    */
    public function setDraft(?AutomationVersion $value): void {
        $this->getBackingStore()->set('draft', $value);
    }

    /**
     * Sets the ended property value. The enrollments Deactivate ended: those active when it landed, now `exited` (ADR 0212). Answered by Deactivate only.
     * @param int|null $value Value to set for the ended property.
    */
    public function setEnded(?int $value): void {
        $this->getBackingStore()->set('ended', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the live property value. What it does now: the version new enrollments begin on; null until first published
     * @param AutomationVersion|null $value Value to set for the live property.
    */
    public function setLive(?AutomationVersion $value): void {
        $this->getBackingStore()->set('live', $value);
    }

    /**
     * Sets the name property value. Automation name
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the publicName property value. The name recipients see on their Preference page, or null when unset.
     * @param string|null $value Value to set for the publicName property.
    */
    public function setPublicName(?string $value): void {
        $this->getBackingStore()->set('publicName', $value);
    }

    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it in `If-Match`; it is the answer's `ETag`
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the segmentObservation property value. Observation progress and the most recent gap for a live Segment Trigger.
     * @param SegmentObservation|null $value Value to set for the segmentObservation property.
    */
    public function setSegmentObservation(?SegmentObservation $value): void {
        $this->getBackingStore()->set('segmentObservation', $value);
    }

    /**
     * Sets the topicId property value. The topic it belongs to (ADR 0276); null for none. It is fixed once a marketing message of the automation was sent.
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
