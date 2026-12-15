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
 * How many entries an Enroll step skipped, by reason. They are the entry checks' reasons, in their order, `inactiveTarget`, the target being inactive or archived, and `dateTrigger`, the target's live version having a date Trigger: no check is made then, and nothing is recorded in the target.
*/
class AutomationEnrollSkippedCounts implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationEnrollSkippedCounts and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationEnrollSkippedCounts
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationEnrollSkippedCounts {
        return new AutomationEnrollSkippedCounts();
    }

    /**
     * Gets the activeEnrollment property value. The Contact had an active Enrollment in the target
     * @return int|null
    */
    public function getActiveEnrollment(): ?int {
        $val = $this->getBackingStore()->get('activeEnrollment');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'activeEnrollment'");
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
     * Gets the cooldown property value. The Contact's previous Enrollment in the target began sooner than its cooldown
     * @return int|null
    */
    public function getCooldown(): ?int {
        $val = $this->getBackingStore()->get('cooldown');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'cooldown'");
    }

    /**
     * Gets the cycle property value. The enrolling Enrollment's chain already passed through the target
     * @return int|null
    */
    public function getCycle(): ?int {
        $val = $this->getBackingStore()->get('cycle');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'cycle'");
    }

    /**
     * Gets the dateTrigger property value. The target's live version has a date Trigger, which only its occurrences enroll into, so no entry check was made
     * @return int|null
    */
    public function getDateTrigger(): ?int {
        $val = $this->getBackingStore()->get('dateTrigger');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dateTrigger'");
    }

    /**
     * Gets the enrollmentCeiling property value. The Contact had 10 active Enrollments in the keyed target, or 10 begun in a day
     * @return int|null
    */
    public function getEnrollmentCeiling(): ?int {
        $val = $this->getBackingStore()->get('enrollmentCeiling');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enrollmentCeiling'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'activeEnrollment' => fn(ParseNode $n) => $o->setActiveEnrollment($n->getIntegerValue()),
            'cooldown' => fn(ParseNode $n) => $o->setCooldown($n->getIntegerValue()),
            'cycle' => fn(ParseNode $n) => $o->setCycle($n->getIntegerValue()),
            'dateTrigger' => fn(ParseNode $n) => $o->setDateTrigger($n->getIntegerValue()),
            'enrollmentCeiling' => fn(ParseNode $n) => $o->setEnrollmentCeiling($n->getIntegerValue()),
            'inactiveTarget' => fn(ParseNode $n) => $o->setInactiveTarget($n->getIntegerValue()),
            'noEnrollmentKey' => fn(ParseNode $n) => $o->setNoEnrollmentKey($n->getIntegerValue()),
            'once' => fn(ParseNode $n) => $o->setOnce($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the inactiveTarget property value. The target was inactive or archived, so no entry check was made
     * @return int|null
    */
    public function getInactiveTarget(): ?int {
        $val = $this->getBackingStore()->get('inactiveTarget');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'inactiveTarget'");
    }

    /**
     * Gets the noEnrollmentKey property value. The entry was refused as no key: the Event copied lacks the property the target's Enrollment key names
     * @return int|null
    */
    public function getNoEnrollmentKey(): ?int {
        $val = $this->getBackingStore()->get('noEnrollmentKey');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'noEnrollmentKey'");
    }

    /**
     * Gets the once property value. The Contact had been enrolled in the target before, under its `once` Entry policy
     * @return int|null
    */
    public function getOnce(): ?int {
        $val = $this->getBackingStore()->get('once');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'once'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('activeEnrollment', $this->getActiveEnrollment());
        $writer->writeIntegerValue('cooldown', $this->getCooldown());
        $writer->writeIntegerValue('cycle', $this->getCycle());
        $writer->writeIntegerValue('dateTrigger', $this->getDateTrigger());
        $writer->writeIntegerValue('enrollmentCeiling', $this->getEnrollmentCeiling());
        $writer->writeIntegerValue('inactiveTarget', $this->getInactiveTarget());
        $writer->writeIntegerValue('noEnrollmentKey', $this->getNoEnrollmentKey());
        $writer->writeIntegerValue('once', $this->getOnce());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the activeEnrollment property value. The Contact had an active Enrollment in the target
     * @param int|null $value Value to set for the activeEnrollment property.
    */
    public function setActiveEnrollment(?int $value): void {
        $this->getBackingStore()->set('activeEnrollment', $value);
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
     * Sets the cooldown property value. The Contact's previous Enrollment in the target began sooner than its cooldown
     * @param int|null $value Value to set for the cooldown property.
    */
    public function setCooldown(?int $value): void {
        $this->getBackingStore()->set('cooldown', $value);
    }

    /**
     * Sets the cycle property value. The enrolling Enrollment's chain already passed through the target
     * @param int|null $value Value to set for the cycle property.
    */
    public function setCycle(?int $value): void {
        $this->getBackingStore()->set('cycle', $value);
    }

    /**
     * Sets the dateTrigger property value. The target's live version has a date Trigger, which only its occurrences enroll into, so no entry check was made
     * @param int|null $value Value to set for the dateTrigger property.
    */
    public function setDateTrigger(?int $value): void {
        $this->getBackingStore()->set('dateTrigger', $value);
    }

    /**
     * Sets the enrollmentCeiling property value. The Contact had 10 active Enrollments in the keyed target, or 10 begun in a day
     * @param int|null $value Value to set for the enrollmentCeiling property.
    */
    public function setEnrollmentCeiling(?int $value): void {
        $this->getBackingStore()->set('enrollmentCeiling', $value);
    }

    /**
     * Sets the inactiveTarget property value. The target was inactive or archived, so no entry check was made
     * @param int|null $value Value to set for the inactiveTarget property.
    */
    public function setInactiveTarget(?int $value): void {
        $this->getBackingStore()->set('inactiveTarget', $value);
    }

    /**
     * Sets the noEnrollmentKey property value. The entry was refused as no key: the Event copied lacks the property the target's Enrollment key names
     * @param int|null $value Value to set for the noEnrollmentKey property.
    */
    public function setNoEnrollmentKey(?int $value): void {
        $this->getBackingStore()->set('noEnrollmentKey', $value);
    }

    /**
     * Sets the once property value. The Contact had been enrolled in the target before, under its `once` Entry policy
     * @param int|null $value Value to set for the once property.
    */
    public function setOnce(?int $value): void {
        $this->getBackingStore()->set('once', $value);
    }

}
