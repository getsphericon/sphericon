<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Trigger that enrolls a Contact when it enters a saved Segment (ADR 0303, ADR 0316). It keeps no copy of the segment: the live version observes the segment version it pinned at Publish, and a draft follows the segment's latest version.
*/
class SegmentTrigger implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SegmentTrigger and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SegmentTrigger
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SegmentTrigger {
        return new SegmentTrigger();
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
     * Gets the cooldownHours property value. The least time, in whole hours, from the beginning of a contact's previous enrollment in anautomation to the beginning of the next, under the `again` entry policy: at least one hour
     * @return int|null
    */
    public function getCooldownHours(): ?int {
        $val = $this->getBackingStore()->get('cooldownHours');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'cooldownHours'");
    }

    /**
     * Gets the entryPolicy property value. Whether an automation enrolls a contact again (ADR 0127): `once` enrolls a contact at most once,ever; `again` enrolls it again once its previous enrollment ended, however it ended, and thecooldown from that enrollment's beginning passed. Either way a contact has at most one activeenrollment in an automation, or one per value of its Enrollment key, by which the policy and thecooldown then count.
     * @return EntryPolicy|null
    */
    public function getEntryPolicy(): ?EntryPolicy {
        $val = $this->getBackingStore()->get('entryPolicy');
        if (is_null($val) || $val instanceof EntryPolicy) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'entryPolicy'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'cooldownHours' => fn(ParseNode $n) => $o->setCooldownHours($n->getIntegerValue()),
            'entryPolicy' => fn(ParseNode $n) => $o->setEntryPolicy($n->getEnumValue(EntryPolicy::class)),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SegmentTrigger_kind::class)),
            'segment' => fn(ParseNode $n) => $o->setSegment($n->getObjectValue([SegmentRef::class, 'createFromDiscriminatorValue'])),
            'segmentVersion' => fn(ParseNode $n) => $o->setSegmentVersion($n->getObjectValue([VersionNumber::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return SegmentTrigger_kind|null
    */
    public function getKind(): ?SegmentTrigger_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SegmentTrigger_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the segment property value. The segment the trigger observes, by its live reference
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
     * Gets the segmentVersion property value. The number of the segment version the live version pinned at Publish, the one whose condition decides who enters; null in a draft, which follows the latest version. A newer version of the segment than this one is adopted by publishing the draft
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('cooldownHours', $this->getCooldownHours());
        $writer->writeEnumValue('entryPolicy', $this->getEntryPolicy());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('segment', $this->getSegment());
        $writer->writeObjectValue('segmentVersion', $this->getSegmentVersion());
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
     * Sets the cooldownHours property value. The least time, in whole hours, from the beginning of a contact's previous enrollment in anautomation to the beginning of the next, under the `again` entry policy: at least one hour
     * @param int|null $value Value to set for the cooldownHours property.
    */
    public function setCooldownHours(?int $value): void {
        $this->getBackingStore()->set('cooldownHours', $value);
    }

    /**
     * Sets the entryPolicy property value. Whether an automation enrolls a contact again (ADR 0127): `once` enrolls a contact at most once,ever; `again` enrolls it again once its previous enrollment ended, however it ended, and thecooldown from that enrollment's beginning passed. Either way a contact has at most one activeenrollment in an automation, or one per value of its Enrollment key, by which the policy and thecooldown then count.
     * @param EntryPolicy|null $value Value to set for the entryPolicy property.
    */
    public function setEntryPolicy(?EntryPolicy $value): void {
        $this->getBackingStore()->set('entryPolicy', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param SegmentTrigger_kind|null $value Value to set for the kind property.
    */
    public function setKind(?SegmentTrigger_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the segment property value. The segment the trigger observes, by its live reference
     * @param SegmentRef|null $value Value to set for the segment property.
    */
    public function setSegment(?SegmentRef $value): void {
        $this->getBackingStore()->set('segment', $value);
    }

    /**
     * Sets the segmentVersion property value. The number of the segment version the live version pinned at Publish, the one whose condition decides who enters; null in a draft, which follows the latest version. A newer version of the segment than this one is adopted by publishing the draft
     * @param VersionNumber|null $value Value to set for the segmentVersion property.
    */
    public function setSegmentVersion(?VersionNumber $value): void {
        $this->getBackingStore()->set('segmentVersion', $value);
    }

}
