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
 * Wait until the next occurrence of a date the Contact holds (ADR 0126), at or after the momentthe Enrollment reaches the Step: `offsetDays` before or after the date, at `localTime` in theContact's time zone, or the Workspace time zone when the Contact has no valid one. A yearly datewaits for its next anniversary, from the year after the date's own; a once date for the dateitself. When there is no such moment within 366 days the Enrollment goes on at once, and thereport counts why: the moment has passed (`past`), the Contact holds no date in the field(`no_date`), or it lies more than 366 days ahead (`beyond_bound`).
*/
class WaitUntilDate implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitUntilDate and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitUntilDate
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitUntilDate {
        return new WaitUntilDate();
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
     * Gets the field property value. The date the occurrences come from
     * @return DateField|null
    */
    public function getField(): ?DateField {
        $val = $this->getBackingStore()->get('field');
        if (is_null($val) || $val instanceof DateField) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'field'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'field' => fn(ParseNode $n) => $o->setField($n->getObjectValue([DateField::class, 'createFromDiscriminatorValue'])),
            'form' => fn(ParseNode $n) => $o->setForm($n->getEnumValue(WaitUntilDate_form::class)),
            'localTime' => fn(ParseNode $n) => $o->setLocalTime($n->getStringValue()),
            'offsetDays' => fn(ParseNode $n) => $o->setOffsetDays($n->getIntegerValue()),
            'recurrence' => fn(ParseNode $n) => $o->setRecurrence($n->getEnumValue(DateRecurrence::class)),
        ];
    }

    /**
     * Gets the form property value. The form property
     * @return WaitUntilDate_form|null
    */
    public function getForm(): ?WaitUntilDate_form {
        $val = $this->getBackingStore()->get('form');
        if (is_null($val) || $val instanceof WaitUntilDate_form) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'form'");
    }

    /**
     * Gets the localTime property value. The time of day of each occurrence, in the Contact's time zone
     * @return string|null
    */
    public function getLocalTime(): ?string {
        $val = $this->getBackingStore()->get('localTime');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'localTime'");
    }

    /**
     * Gets the offsetDays property value. Days before (negative) or after the date
     * @return int|null
    */
    public function getOffsetDays(): ?int {
        $val = $this->getBackingStore()->get('offsetDays');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'offsetDays'");
    }

    /**
     * Gets the recurrence property value. Every year, or once
     * @return DateRecurrence|null
    */
    public function getRecurrence(): ?DateRecurrence {
        $val = $this->getBackingStore()->get('recurrence');
        if (is_null($val) || $val instanceof DateRecurrence) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recurrence'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('field', $this->getField());
        $writer->writeEnumValue('form', $this->getForm());
        $writer->writeStringValue('localTime', $this->getLocalTime());
        $writer->writeIntegerValue('offsetDays', $this->getOffsetDays());
        $writer->writeEnumValue('recurrence', $this->getRecurrence());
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
     * Sets the field property value. The date the occurrences come from
     * @param DateField|null $value Value to set for the field property.
    */
    public function setField(?DateField $value): void {
        $this->getBackingStore()->set('field', $value);
    }

    /**
     * Sets the form property value. The form property
     * @param WaitUntilDate_form|null $value Value to set for the form property.
    */
    public function setForm(?WaitUntilDate_form $value): void {
        $this->getBackingStore()->set('form', $value);
    }

    /**
     * Sets the localTime property value. The time of day of each occurrence, in the Contact's time zone
     * @param string|null $value Value to set for the localTime property.
    */
    public function setLocalTime(?string $value): void {
        $this->getBackingStore()->set('localTime', $value);
    }

    /**
     * Sets the offsetDays property value. Days before (negative) or after the date
     * @param int|null $value Value to set for the offsetDays property.
    */
    public function setOffsetDays(?int $value): void {
        $this->getBackingStore()->set('offsetDays', $value);
    }

    /**
     * Sets the recurrence property value. Every year, or once
     * @param DateRecurrence|null $value Value to set for the recurrence property.
    */
    public function setRecurrence(?DateRecurrence $value): void {
        $this->getBackingStore()->set('recurrence', $value);
    }

}
