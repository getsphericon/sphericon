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
 * How many entries into an automation were skipped, by reason
*/
class AutomationSkippedCounts implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationSkippedCounts and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationSkippedCounts
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationSkippedCounts {
        return new AutomationSkippedCounts();
    }

    /**
     * Gets the activeEnrollment property value. Entries whose Event occurred while an enrollment of the contact was active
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
     * Gets the cooldown property value. Entries sooner after the beginning of the contact's previous enrollment than the cooldown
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
     * Gets the cycle property value. Entries caused by a chain of events that already passed through the automation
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
     * Gets the enrollmentCeiling property value. Entries of a contact that had 10 active enrollments in the keyed automation, or 10 begun in aday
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
            'enrollmentCeiling' => fn(ParseNode $n) => $o->setEnrollmentCeiling($n->getIntegerValue()),
            'missed' => fn(ParseNode $n) => $o->setMissed($n->getIntegerValue()),
            'noEnrollmentKey' => fn(ParseNode $n) => $o->setNoEnrollmentKey($n->getIntegerValue()),
            'once' => fn(ParseNode $n) => $o->setOnce($n->getIntegerValue()),
            'sendLocked' => fn(ParseNode $n) => $o->setSendLocked($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the missed property value. Occurrences of a date Trigger (ADR 0126) the scheduler reached 24 hours late or more whiletheir date was already set at their moment, which enroll no one; a date set after itsoccurrence counts nothing
     * @return int|null
    */
    public function getMissed(): ?int {
        $val = $this->getBackingStore()->get('missed');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'missed'");
    }

    /**
     * Gets the noEnrollmentKey property value. Entries whose Event lacked the property the automation's Enrollment key names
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
     * Gets the once property value. Entries of a contact enrolled in the automation before, which enrolls a contact once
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
     * Gets the sendLocked property value. Occurrences of a date Trigger whose date was set through an Agent connection without mcp:send, whichenroll no one while it stays so; a later write of another value without the mark may still enroll the sameoccurrence within 24 hours, which then counts as entered too
     * @return int|null
    */
    public function getSendLocked(): ?int {
        $val = $this->getBackingStore()->get('sendLocked');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendLocked'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('activeEnrollment', $this->getActiveEnrollment());
        $writer->writeIntegerValue('cooldown', $this->getCooldown());
        $writer->writeIntegerValue('cycle', $this->getCycle());
        $writer->writeIntegerValue('enrollmentCeiling', $this->getEnrollmentCeiling());
        $writer->writeIntegerValue('missed', $this->getMissed());
        $writer->writeIntegerValue('noEnrollmentKey', $this->getNoEnrollmentKey());
        $writer->writeIntegerValue('once', $this->getOnce());
        $writer->writeIntegerValue('sendLocked', $this->getSendLocked());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the activeEnrollment property value. Entries whose Event occurred while an enrollment of the contact was active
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
     * Sets the cooldown property value. Entries sooner after the beginning of the contact's previous enrollment than the cooldown
     * @param int|null $value Value to set for the cooldown property.
    */
    public function setCooldown(?int $value): void {
        $this->getBackingStore()->set('cooldown', $value);
    }

    /**
     * Sets the cycle property value. Entries caused by a chain of events that already passed through the automation
     * @param int|null $value Value to set for the cycle property.
    */
    public function setCycle(?int $value): void {
        $this->getBackingStore()->set('cycle', $value);
    }

    /**
     * Sets the enrollmentCeiling property value. Entries of a contact that had 10 active enrollments in the keyed automation, or 10 begun in aday
     * @param int|null $value Value to set for the enrollmentCeiling property.
    */
    public function setEnrollmentCeiling(?int $value): void {
        $this->getBackingStore()->set('enrollmentCeiling', $value);
    }

    /**
     * Sets the missed property value. Occurrences of a date Trigger (ADR 0126) the scheduler reached 24 hours late or more whiletheir date was already set at their moment, which enroll no one; a date set after itsoccurrence counts nothing
     * @param int|null $value Value to set for the missed property.
    */
    public function setMissed(?int $value): void {
        $this->getBackingStore()->set('missed', $value);
    }

    /**
     * Sets the noEnrollmentKey property value. Entries whose Event lacked the property the automation's Enrollment key names
     * @param int|null $value Value to set for the noEnrollmentKey property.
    */
    public function setNoEnrollmentKey(?int $value): void {
        $this->getBackingStore()->set('noEnrollmentKey', $value);
    }

    /**
     * Sets the once property value. Entries of a contact enrolled in the automation before, which enrolls a contact once
     * @param int|null $value Value to set for the once property.
    */
    public function setOnce(?int $value): void {
        $this->getBackingStore()->set('once', $value);
    }

    /**
     * Sets the sendLocked property value. Occurrences of a date Trigger whose date was set through an Agent connection without mcp:send, whichenroll no one while it stays so; a later write of another value without the mark may still enroll the sameoccurrence within 24 hours, which then counts as entered too
     * @param int|null $value Value to set for the sendLocked property.
    */
    public function setSendLocked(?int $value): void {
        $this->getBackingStore()->set('sendLocked', $value);
    }

}
