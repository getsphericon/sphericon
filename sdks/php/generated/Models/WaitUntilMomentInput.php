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
 * Composed type wrapper for classes WaitUntilDateInput, WaitUntilTimeOfDayInput
*/
class WaitUntilMomentInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitUntilMomentInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitUntilMomentInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitUntilMomentInput {
        $result = new WaitUntilMomentInput();
        $mappingValueNode = $parseNode->getChildNode("form");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('date' === $mappingValue) {
                $result->setWaitUntilDateInput(new WaitUntilDateInput());
            } else if ('time_of_day' === $mappingValue) {
                $result->setWaitUntilTimeOfDayInput(new WaitUntilTimeOfDayInput());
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
        if ($this->getWaitUntilDateInput() !== null) {
            return $this->getWaitUntilDateInput()->getFieldDeserializers();
        } else if ($this->getWaitUntilTimeOfDayInput() !== null) {
            return $this->getWaitUntilTimeOfDayInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the WaitUntilDateInput property value. Composed type representation for type WaitUntilDateInput
     * @return WaitUntilDateInput|null
    */
    public function getWaitUntilDateInput(): ?WaitUntilDateInput {
        $val = $this->getBackingStore()->get('waitUntilDateInput');
        if (is_null($val) || $val instanceof WaitUntilDateInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitUntilDateInput'");
    }

    /**
     * Gets the WaitUntilTimeOfDayInput property value. Composed type representation for type WaitUntilTimeOfDayInput
     * @return WaitUntilTimeOfDayInput|null
    */
    public function getWaitUntilTimeOfDayInput(): ?WaitUntilTimeOfDayInput {
        $val = $this->getBackingStore()->get('waitUntilTimeOfDayInput');
        if (is_null($val) || $val instanceof WaitUntilTimeOfDayInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitUntilTimeOfDayInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getWaitUntilDateInput() !== null) {
            $writer->writeObjectValue(null, $this->getWaitUntilDateInput());
        } else if ($this->getWaitUntilTimeOfDayInput() !== null) {
            $writer->writeObjectValue(null, $this->getWaitUntilTimeOfDayInput());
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
     * Sets the WaitUntilDateInput property value. Composed type representation for type WaitUntilDateInput
     * @param WaitUntilDateInput|null $value Value to set for the WaitUntilDateInput property.
    */
    public function setWaitUntilDateInput(?WaitUntilDateInput $value): void {
        $this->getBackingStore()->set('waitUntilDateInput', $value);
    }

    /**
     * Sets the WaitUntilTimeOfDayInput property value. Composed type representation for type WaitUntilTimeOfDayInput
     * @param WaitUntilTimeOfDayInput|null $value Value to set for the WaitUntilTimeOfDayInput property.
    */
    public function setWaitUntilTimeOfDayInput(?WaitUntilTimeOfDayInput $value): void {
        $this->getBackingStore()->set('waitUntilTimeOfDayInput', $value);
    }

}
