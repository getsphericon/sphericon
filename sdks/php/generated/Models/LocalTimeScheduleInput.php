<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\Date;

/**
 * The local-time form of a request's schedule (ADR 0157): a date and a time of day reached in each Recipient's time zone. A time that has already come in UTC+14 is a 409 `local_time_passed` naming the earliest date the time of day can still take
*/
class LocalTimeScheduleInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new LocalTimeScheduleInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return LocalTimeScheduleInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): LocalTimeScheduleInput {
        return new LocalTimeScheduleInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the date property value. The date the local time is on
     * @return Date|null
    */
    public function getDate(): ?Date {
        $val = $this->getBackingStore()->get('date');
        if (is_null($val) || $val instanceof Date) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'date'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'date' => fn(ParseNode $n) => $o->setDate($n->getDateValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(LocalTimeScheduleInput_kind::class)),
            'time' => fn(ParseNode $n) => $o->setTime($n->getStringValue()),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return LocalTimeScheduleInput_kind|null
    */
    public function getKind(): ?LocalTimeScheduleInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof LocalTimeScheduleInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the time property value. The local time of day, in whole minutes
     * @return string|null
    */
    public function getTime(): ?string {
        $val = $this->getBackingStore()->get('time');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'time'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeDateValue('date', $this->getDate());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeStringValue('time', $this->getTime());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the date property value. The date the local time is on
     * @param Date|null $value Value to set for the date property.
    */
    public function setDate(?Date $value): void {
        $this->getBackingStore()->set('date', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param LocalTimeScheduleInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?LocalTimeScheduleInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the time property value. The local time of day, in whole minutes
     * @param string|null $value Value to set for the time property.
    */
    public function setTime(?string $value): void {
        $this->getBackingStore()->set('time', $value);
    }

}
