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
 * The hours a Sending window is open on one day of the week, in the recipient's local time
*/
class SendingWindowHours implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SendingWindowHours and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SendingWindowHours
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SendingWindowHours {
        return new SendingWindowHours();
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
     * Gets the day property value. The day, in the recipient's local time
     * @return Weekday|null
    */
    public function getDay(): ?Weekday {
        $val = $this->getBackingStore()->get('day');
        if (is_null($val) || $val instanceof Weekday) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'day'");
    }

    /**
     * Gets the endMinute property value. The minute of the day it closes, after it opens
     * @return int|null
    */
    public function getEndMinute(): ?int {
        $val = $this->getBackingStore()->get('endMinute');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'endMinute'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'day' => fn(ParseNode $n) => $o->setDay($n->getEnumValue(Weekday::class)),
            'endMinute' => fn(ParseNode $n) => $o->setEndMinute($n->getIntegerValue()),
            'startMinute' => fn(ParseNode $n) => $o->setStartMinute($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the startMinute property value. The minute of the day it opens
     * @return int|null
    */
    public function getStartMinute(): ?int {
        $val = $this->getBackingStore()->get('startMinute');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'startMinute'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('day', $this->getDay());
        $writer->writeIntegerValue('endMinute', $this->getEndMinute());
        $writer->writeIntegerValue('startMinute', $this->getStartMinute());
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
     * Sets the day property value. The day, in the recipient's local time
     * @param Weekday|null $value Value to set for the day property.
    */
    public function setDay(?Weekday $value): void {
        $this->getBackingStore()->set('day', $value);
    }

    /**
     * Sets the endMinute property value. The minute of the day it closes, after it opens
     * @param int|null $value Value to set for the endMinute property.
    */
    public function setEndMinute(?int $value): void {
        $this->getBackingStore()->set('endMinute', $value);
    }

    /**
     * Sets the startMinute property value. The minute of the day it opens
     * @param int|null $value Value to set for the startMinute property.
    */
    public function setStartMinute(?int $value): void {
        $this->getBackingStore()->set('startMinute', $value);
    }

}
