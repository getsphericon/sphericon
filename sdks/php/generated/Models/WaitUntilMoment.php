<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes WaitUntilDate, WaitUntilTimeOfDay
*/
class WaitUntilMoment implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitUntilMoment and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitUntilMoment
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitUntilMoment {
        $result = new WaitUntilMoment();
        $mappingValueNode = $parseNode->getChildNode("form");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('date' === $mappingValue) {
                $result->setWaitUntilDate(new WaitUntilDate());
            } else if ('time_of_day' === $mappingValue) {
                $result->setWaitUntilTimeOfDay(new WaitUntilTimeOfDay());
            }
        }
        return $result;
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getWaitUntilDate() !== null) {
            return $this->getWaitUntilDate()->getFieldDeserializers();
        } else if ($this->getWaitUntilTimeOfDay() !== null) {
            return $this->getWaitUntilTimeOfDay()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the WaitUntilDate property value. Composed type representation for type WaitUntilDate
     * @return WaitUntilDate|null
    */
    public function getWaitUntilDate(): ?WaitUntilDate {
        $val = $this->getBackingStore()->get('waitUntilDate');
        if (is_null($val) || $val instanceof WaitUntilDate) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitUntilDate'");
    }

    /**
     * Gets the WaitUntilTimeOfDay property value. Composed type representation for type WaitUntilTimeOfDay
     * @return WaitUntilTimeOfDay|null
    */
    public function getWaitUntilTimeOfDay(): ?WaitUntilTimeOfDay {
        $val = $this->getBackingStore()->get('waitUntilTimeOfDay');
        if (is_null($val) || $val instanceof WaitUntilTimeOfDay) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitUntilTimeOfDay'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getWaitUntilDate() !== null) {
            $writer->writeObjectValue(null, $this->getWaitUntilDate());
        } else if ($this->getWaitUntilTimeOfDay() !== null) {
            $writer->writeObjectValue(null, $this->getWaitUntilTimeOfDay());
        }
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the WaitUntilDate property value. Composed type representation for type WaitUntilDate
     * @param WaitUntilDate|null $value Value to set for the WaitUntilDate property.
    */
    public function setWaitUntilDate(?WaitUntilDate $value): void {
        $this->getBackingStore()->set('waitUntilDate', $value);
    }

    /**
     * Sets the WaitUntilTimeOfDay property value. Composed type representation for type WaitUntilTimeOfDay
     * @param WaitUntilTimeOfDay|null $value Value to set for the WaitUntilTimeOfDay property.
    */
    public function setWaitUntilTimeOfDay(?WaitUntilTimeOfDay $value): void {
        $this->getBackingStore()->set('waitUntilTimeOfDay', $value);
    }

}
