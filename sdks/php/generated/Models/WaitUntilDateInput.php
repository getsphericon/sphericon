<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Wait until the next occurrence of a date the Contact holds, as a request writes it
*/
class WaitUntilDateInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitUntilDateInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitUntilDateInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitUntilDateInput {
        return new WaitUntilDateInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the field property value. The date the occurrences come from: the birthday, or a datetime Custom field of theWorkspace's catalogue
     * @return DateFieldInput|null
    */
    public function getField(): ?DateFieldInput {
        $val = $this->getBackingStore()->get('field');
        if (is_null($val) || $val instanceof DateFieldInput) {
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
            'field' => fn(ParseNode $n) => $o->setField($n->getObjectValue([DateFieldInput::class, 'createFromDiscriminatorValue'])),
            'form' => fn(ParseNode $n) => $o->setForm($n->getEnumValue(WaitUntilDateInput_form::class)),
            'localTime' => fn(ParseNode $n) => $o->setLocalTime($n->getStringValue()),
            'offsetDays' => fn(ParseNode $n) => $o->setOffsetDays($n->getIntegerValue()),
            'recurrence' => fn(ParseNode $n) => $o->setRecurrence($n->getEnumValue(DateRecurrence::class)),
        ];
    }

    /**
     * Gets the form property value. The form property
     * @return WaitUntilDateInput_form|null
    */
    public function getForm(): ?WaitUntilDateInput_form {
        $val = $this->getBackingStore()->get('form');
        if (is_null($val) || $val instanceof WaitUntilDateInput_form) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'form'");
    }

    /**
     * Gets the localTime property value. The time of day of each occurrence, `HH:MM`, in the Contact's time zone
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
     * Gets the offsetDays property value. Days before (negative) or after the date, within 365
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
     * Gets the recurrence property value. Every year, or once; the birthday is only yearly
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
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the field property value. The date the occurrences come from: the birthday, or a datetime Custom field of theWorkspace's catalogue
     * @param DateFieldInput|null $value Value to set for the field property.
    */
    public function setField(?DateFieldInput $value): void {
        $this->getBackingStore()->set('field', $value);
    }

    /**
     * Sets the form property value. The form property
     * @param WaitUntilDateInput_form|null $value Value to set for the form property.
    */
    public function setForm(?WaitUntilDateInput_form $value): void {
        $this->getBackingStore()->set('form', $value);
    }

    /**
     * Sets the localTime property value. The time of day of each occurrence, `HH:MM`, in the Contact's time zone
     * @param string|null $value Value to set for the localTime property.
    */
    public function setLocalTime(?string $value): void {
        $this->getBackingStore()->set('localTime', $value);
    }

    /**
     * Sets the offsetDays property value. Days before (negative) or after the date, within 365
     * @param int|null $value Value to set for the offsetDays property.
    */
    public function setOffsetDays(?int $value): void {
        $this->getBackingStore()->set('offsetDays', $value);
    }

    /**
     * Sets the recurrence property value. Every year, or once; the birthday is only yearly
     * @param DateRecurrence|null $value Value to set for the recurrence property.
    */
    public function setRecurrence(?DateRecurrence $value): void {
        $this->getBackingStore()->set('recurrence', $value);
    }

}
