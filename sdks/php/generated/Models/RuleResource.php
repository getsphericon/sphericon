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
 * A Rule: a stateless reaction to an Event. When any of its Trigger events is recorded for aContact and its condition holds, its Actions run at once, in order. Its definition is versioned(ADR 0065): an edit writes the draft, and publishing, a separate send-class operation, makes itlive. Created Rules are inactive.
*/
class RuleResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RuleResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RuleResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RuleResource {
        return new RuleResource();
    }

    /**
     * Gets the activatedAt property value. When the Rule last became active by Publish. It acts only on Events recorded after it.
     * @return Timestamp|null
    */
    public function getActivatedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('activatedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'activatedAt'");
    }

    /**
     * Gets the activityState property value. Whether it acts: active reacts to Events, inactive acts on nothing
     * @return RuleActivityState|null
    */
    public function getActivityState(): ?RuleActivityState {
        $val = $this->getBackingStore()->get('activityState');
        if (is_null($val) || $val instanceof RuleActivityState) {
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
     * Gets the discardedAt property value. When the Rule was deleted (discarded): it is kept with its Firings, read by id only, never fires and changes no more. Null while it is kept.
     * @return Timestamp|null
    */
    public function getDiscardedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('discardedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'discardedAt'");
    }

    /**
     * Gets the draft property value. Unpublished changes, the one version above live; null when there are none
     * @return RuleVersion|null
    */
    public function getDraft(): ?RuleVersion {
        $val = $this->getBackingStore()->get('draft');
        if (is_null($val) || $val instanceof RuleVersion) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'draft'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'activatedAt' => fn(ParseNode $n) => $o->setActivatedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'activityState' => fn(ParseNode $n) => $o->setActivityState($n->getEnumValue(RuleActivityState::class)),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'discardedAt' => fn(ParseNode $n) => $o->setDiscardedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'draft' => fn(ParseNode $n) => $o->setDraft($n->getObjectValue([RuleVersion::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'live' => fn(ParseNode $n) => $o->setLive($n->getObjectValue([RuleVersion::class, 'createFromDiscriminatorValue'])),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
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
     * Gets the live property value. What the Rule does now; null until it is first published
     * @return RuleVersion|null
    */
    public function getLive(): ?RuleVersion {
        $val = $this->getBackingStore()->get('live');
        if (is_null($val) || $val instanceof RuleVersion) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'live'");
    }

    /**
     * Gets the name property value. Rule name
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
        $writer->writeObjectValue('activatedAt', $this->getActivatedAt());
        $writer->writeEnumValue('activityState', $this->getActivityState());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('discardedAt', $this->getDiscardedAt());
        $writer->writeObjectValue('draft', $this->getDraft());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('live', $this->getLive());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeDateTimeValue('updatedAt', $this->getUpdatedAt());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the activatedAt property value. When the Rule last became active by Publish. It acts only on Events recorded after it.
     * @param Timestamp|null $value Value to set for the activatedAt property.
    */
    public function setActivatedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('activatedAt', $value);
    }

    /**
     * Sets the activityState property value. Whether it acts: active reacts to Events, inactive acts on nothing
     * @param RuleActivityState|null $value Value to set for the activityState property.
    */
    public function setActivityState(?RuleActivityState $value): void {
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
     * Sets the discardedAt property value. When the Rule was deleted (discarded): it is kept with its Firings, read by id only, never fires and changes no more. Null while it is kept.
     * @param Timestamp|null $value Value to set for the discardedAt property.
    */
    public function setDiscardedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('discardedAt', $value);
    }

    /**
     * Sets the draft property value. Unpublished changes, the one version above live; null when there are none
     * @param RuleVersion|null $value Value to set for the draft property.
    */
    public function setDraft(?RuleVersion $value): void {
        $this->getBackingStore()->set('draft', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the live property value. What the Rule does now; null until it is first published
     * @param RuleVersion|null $value Value to set for the live property.
    */
    public function setLive(?RuleVersion $value): void {
        $this->getBackingStore()->set('live', $value);
    }

    /**
     * Sets the name property value. Rule name
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it in `If-Match`; it is the answer's `ETag`
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param DateTime|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

}
