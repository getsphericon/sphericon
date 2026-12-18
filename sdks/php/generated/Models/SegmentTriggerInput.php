<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Select a saved Segment. Saving the same Segment keeps the reviewed copy unless refreshed.
*/
class SegmentTriggerInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SegmentTriggerInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setCooldownHours(1);
        $this->setEntryPolicy(new EntryPolicy('once'));
        $this->setRefresh(false);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SegmentTriggerInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SegmentTriggerInput {
        return new SegmentTriggerInput();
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SegmentTriggerInput_kind::class)),
            'refresh' => fn(ParseNode $n) => $o->setRefresh($n->getBooleanValue()),
            'segmentId' => fn(ParseNode $n) => $o->setSegmentId($n->getStringValue()),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return SegmentTriggerInput_kind|null
    */
    public function getKind(): ?SegmentTriggerInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SegmentTriggerInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the refresh property value. Replace the reviewed audience with the Segment's current Condition and source metadata.
     * @return bool|null
    */
    public function getRefresh(): ?bool {
        $val = $this->getBackingStore()->get('refresh');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'refresh'");
    }

    /**
     * Gets the segmentId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getSegmentId(): ?string {
        $val = $this->getBackingStore()->get('segmentId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segmentId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('cooldownHours', $this->getCooldownHours());
        $writer->writeEnumValue('entryPolicy', $this->getEntryPolicy());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeBooleanValue('refresh', $this->getRefresh());
        $writer->writeStringValue('segmentId', $this->getSegmentId());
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
     * @param SegmentTriggerInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?SegmentTriggerInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the refresh property value. Replace the reviewed audience with the Segment's current Condition and source metadata.
     * @param bool|null $value Value to set for the refresh property.
    */
    public function setRefresh(?bool $value): void {
        $this->getBackingStore()->set('refresh', $value);
    }

    /**
     * Sets the segmentId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the segmentId property.
    */
    public function setSegmentId(?string $value): void {
        $this->getBackingStore()->set('segmentId', $value);
    }

}
