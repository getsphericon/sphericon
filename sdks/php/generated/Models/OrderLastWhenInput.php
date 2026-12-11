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
 * Composed type wrapper for classes MomentTestInput, WithinLastTestInput
*/
class OrderLastWhenInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OrderLastWhenInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OrderLastWhenInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OrderLastWhenInput {
        $result = new OrderLastWhenInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('moment' === $mappingValue) {
                $result->setMomentTestInput(new MomentTestInput());
            } else if ('withinLast' === $mappingValue) {
                $result->setWithinLastTestInput(new WithinLastTestInput());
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
        if ($this->getMomentTestInput() !== null) {
            return $this->getMomentTestInput()->getFieldDeserializers();
        } else if ($this->getWithinLastTestInput() !== null) {
            return $this->getWithinLastTestInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the MomentTestInput property value. Composed type representation for type MomentTestInput
     * @return MomentTestInput|null
    */
    public function getMomentTestInput(): ?MomentTestInput {
        $val = $this->getBackingStore()->get('momentTestInput');
        if (is_null($val) || $val instanceof MomentTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'momentTestInput'");
    }

    /**
     * Gets the WithinLastTestInput property value. Composed type representation for type WithinLastTestInput
     * @return WithinLastTestInput|null
    */
    public function getWithinLastTestInput(): ?WithinLastTestInput {
        $val = $this->getBackingStore()->get('withinLastTestInput');
        if (is_null($val) || $val instanceof WithinLastTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'withinLastTestInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getMomentTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getMomentTestInput());
        } else if ($this->getWithinLastTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getWithinLastTestInput());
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
     * Sets the MomentTestInput property value. Composed type representation for type MomentTestInput
     * @param MomentTestInput|null $value Value to set for the MomentTestInput property.
    */
    public function setMomentTestInput(?MomentTestInput $value): void {
        $this->getBackingStore()->set('momentTestInput', $value);
    }

    /**
     * Sets the WithinLastTestInput property value. Composed type representation for type WithinLastTestInput
     * @param WithinLastTestInput|null $value Value to set for the WithinLastTestInput property.
    */
    public function setWithinLastTestInput(?WithinLastTestInput $value): void {
        $this->getBackingStore()->set('withinLastTestInput', $value);
    }

}
