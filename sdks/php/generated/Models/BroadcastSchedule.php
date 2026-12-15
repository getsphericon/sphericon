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
use Microsoft\Kiota\Abstractions\Types\Date;

/**
 * A Broadcast's schedule, by `kind`: the moment it sends at, or the local time it sends at in each Recipient's time zone (ADR 0157)
*/
class BroadcastSchedule implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BroadcastSchedule and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BroadcastSchedule
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BroadcastSchedule {
        return new BroadcastSchedule();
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
     * Gets the at property value. The instant the broadcast sends at
     * @return DateTime|null
    */
    public function getAt(): ?DateTime {
        $val = $this->getBackingStore()->get('at');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'at'");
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
     * Gets the endsAt property value. When the send ends: the moment the time comes in UTC−12, the last time zone to reach it. A send held or paced later ends later
     * @return DateTime|null
    */
    public function getEndsAt(): ?DateTime {
        $val = $this->getBackingStore()->get('endsAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'endsAt'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'at' => fn(ParseNode $n) => $o->setAt($n->getDateTimeValue()),
            'date' => fn(ParseNode $n) => $o->setDate($n->getDateValue()),
            'endsAt' => fn(ParseNode $n) => $o->setEndsAt($n->getDateTimeValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(BroadcastSchedule_kind::class)),
            'startsAt' => fn(ParseNode $n) => $o->setStartsAt($n->getDateTimeValue()),
            'time' => fn(ParseNode $n) => $o->setTime($n->getStringValue()),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return BroadcastSchedule_kind|null
    */
    public function getKind(): ?BroadcastSchedule_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof BroadcastSchedule_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the startsAt property value. When the send starts: the moment the time comes in UTC+14, the first time zone to reach it. The plan runs then
     * @return DateTime|null
    */
    public function getStartsAt(): ?DateTime {
        $val = $this->getBackingStore()->get('startsAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'startsAt'");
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
        $writer->writeDateTimeValue('at', $this->getAt());
        $writer->writeDateValue('date', $this->getDate());
        $writer->writeDateTimeValue('endsAt', $this->getEndsAt());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeDateTimeValue('startsAt', $this->getStartsAt());
        $writer->writeStringValue('time', $this->getTime());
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
     * Sets the at property value. The instant the broadcast sends at
     * @param DateTime|null $value Value to set for the at property.
    */
    public function setAt(?DateTime $value): void {
        $this->getBackingStore()->set('at', $value);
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
     * Sets the endsAt property value. When the send ends: the moment the time comes in UTC−12, the last time zone to reach it. A send held or paced later ends later
     * @param DateTime|null $value Value to set for the endsAt property.
    */
    public function setEndsAt(?DateTime $value): void {
        $this->getBackingStore()->set('endsAt', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param BroadcastSchedule_kind|null $value Value to set for the kind property.
    */
    public function setKind(?BroadcastSchedule_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the startsAt property value. When the send starts: the moment the time comes in UTC+14, the first time zone to reach it. The plan runs then
     * @param DateTime|null $value Value to set for the startsAt property.
    */
    public function setStartsAt(?DateTime $value): void {
        $this->getBackingStore()->set('startsAt', $value);
    }

    /**
     * Sets the time property value. The local time of day, in whole minutes
     * @param string|null $value Value to set for the time property.
    */
    public function setTime(?string $value): void {
        $this->getBackingStore()->set('time', $value);
    }

}
