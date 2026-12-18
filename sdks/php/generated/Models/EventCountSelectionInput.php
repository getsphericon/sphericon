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
 * Composed type wrapper for classes CountCustomerEventSelectionInput, CountSystemEventSelectionInput, InstanceActivityEventSelectionInput
*/
class EventCountSelectionInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventCountSelectionInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventCountSelectionInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventCountSelectionInput {
        $result = new EventCountSelectionInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('customer' === $mappingValue) {
                $result->setCountCustomerEventSelectionInput(new CountCustomerEventSelectionInput());
            } else if ('system' === $mappingValue) {
                $result->setCountSystemEventSelectionInput(new CountSystemEventSelectionInput());
            } else if ('instanceActivity' === $mappingValue) {
                $result->setInstanceActivityEventSelectionInput(new InstanceActivityEventSelectionInput());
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
     * Gets the CountCustomerEventSelectionInput property value. Composed type representation for type CountCustomerEventSelectionInput
     * @return CountCustomerEventSelectionInput|null
    */
    public function getCountCustomerEventSelectionInput(): ?CountCustomerEventSelectionInput {
        $val = $this->getBackingStore()->get('countCustomerEventSelectionInput');
        if (is_null($val) || $val instanceof CountCustomerEventSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'countCustomerEventSelectionInput'");
    }

    /**
     * Gets the CountSystemEventSelectionInput property value. Composed type representation for type CountSystemEventSelectionInput
     * @return CountSystemEventSelectionInput|null
    */
    public function getCountSystemEventSelectionInput(): ?CountSystemEventSelectionInput {
        $val = $this->getBackingStore()->get('countSystemEventSelectionInput');
        if (is_null($val) || $val instanceof CountSystemEventSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'countSystemEventSelectionInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getCountCustomerEventSelectionInput() !== null) {
            return $this->getCountCustomerEventSelectionInput()->getFieldDeserializers();
        } else if ($this->getCountSystemEventSelectionInput() !== null) {
            return $this->getCountSystemEventSelectionInput()->getFieldDeserializers();
        } else if ($this->getInstanceActivityEventSelectionInput() !== null) {
            return $this->getInstanceActivityEventSelectionInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the InstanceActivityEventSelectionInput property value. Composed type representation for type InstanceActivityEventSelectionInput
     * @return InstanceActivityEventSelectionInput|null
    */
    public function getInstanceActivityEventSelectionInput(): ?InstanceActivityEventSelectionInput {
        $val = $this->getBackingStore()->get('instanceActivityEventSelectionInput');
        if (is_null($val) || $val instanceof InstanceActivityEventSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'instanceActivityEventSelectionInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getCountCustomerEventSelectionInput() !== null) {
            $writer->writeObjectValue(null, $this->getCountCustomerEventSelectionInput());
        } else if ($this->getCountSystemEventSelectionInput() !== null) {
            $writer->writeObjectValue(null, $this->getCountSystemEventSelectionInput());
        } else if ($this->getInstanceActivityEventSelectionInput() !== null) {
            $writer->writeObjectValue(null, $this->getInstanceActivityEventSelectionInput());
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
     * Sets the CountCustomerEventSelectionInput property value. Composed type representation for type CountCustomerEventSelectionInput
     * @param CountCustomerEventSelectionInput|null $value Value to set for the CountCustomerEventSelectionInput property.
    */
    public function setCountCustomerEventSelectionInput(?CountCustomerEventSelectionInput $value): void {
        $this->getBackingStore()->set('countCustomerEventSelectionInput', $value);
    }

    /**
     * Sets the CountSystemEventSelectionInput property value. Composed type representation for type CountSystemEventSelectionInput
     * @param CountSystemEventSelectionInput|null $value Value to set for the CountSystemEventSelectionInput property.
    */
    public function setCountSystemEventSelectionInput(?CountSystemEventSelectionInput $value): void {
        $this->getBackingStore()->set('countSystemEventSelectionInput', $value);
    }

    /**
     * Sets the InstanceActivityEventSelectionInput property value. Composed type representation for type InstanceActivityEventSelectionInput
     * @param InstanceActivityEventSelectionInput|null $value Value to set for the InstanceActivityEventSelectionInput property.
    */
    public function setInstanceActivityEventSelectionInput(?InstanceActivityEventSelectionInput $value): void {
        $this->getBackingStore()->set('instanceActivityEventSelectionInput', $value);
    }

}
