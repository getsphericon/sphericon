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
 * Composed type wrapper for classes CustomerEventSelectionInput, InstanceActivityEventSelectionInput, RuleSystemEventSelectionInput
*/
class RuleEventSelectionInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RuleEventSelectionInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RuleEventSelectionInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RuleEventSelectionInput {
        $result = new RuleEventSelectionInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('customer' === $mappingValue) {
                $result->setCustomerEventSelectionInput(new CustomerEventSelectionInput());
            } else if ('instanceActivity' === $mappingValue) {
                $result->setInstanceActivityEventSelectionInput(new InstanceActivityEventSelectionInput());
            } else if ('system' === $mappingValue) {
                $result->setRuleSystemEventSelectionInput(new RuleSystemEventSelectionInput());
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
     * Gets the CustomerEventSelectionInput property value. Composed type representation for type CustomerEventSelectionInput
     * @return CustomerEventSelectionInput|null
    */
    public function getCustomerEventSelectionInput(): ?CustomerEventSelectionInput {
        $val = $this->getBackingStore()->get('customerEventSelectionInput');
        if (is_null($val) || $val instanceof CustomerEventSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'customerEventSelectionInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getCustomerEventSelectionInput() !== null) {
            return $this->getCustomerEventSelectionInput()->getFieldDeserializers();
        } else if ($this->getInstanceActivityEventSelectionInput() !== null) {
            return $this->getInstanceActivityEventSelectionInput()->getFieldDeserializers();
        } else if ($this->getRuleSystemEventSelectionInput() !== null) {
            return $this->getRuleSystemEventSelectionInput()->getFieldDeserializers();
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
     * Gets the RuleSystemEventSelectionInput property value. Composed type representation for type RuleSystemEventSelectionInput
     * @return RuleSystemEventSelectionInput|null
    */
    public function getRuleSystemEventSelectionInput(): ?RuleSystemEventSelectionInput {
        $val = $this->getBackingStore()->get('ruleSystemEventSelectionInput');
        if (is_null($val) || $val instanceof RuleSystemEventSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'ruleSystemEventSelectionInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getCustomerEventSelectionInput() !== null) {
            $writer->writeObjectValue(null, $this->getCustomerEventSelectionInput());
        } else if ($this->getInstanceActivityEventSelectionInput() !== null) {
            $writer->writeObjectValue(null, $this->getInstanceActivityEventSelectionInput());
        } else if ($this->getRuleSystemEventSelectionInput() !== null) {
            $writer->writeObjectValue(null, $this->getRuleSystemEventSelectionInput());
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
     * Sets the CustomerEventSelectionInput property value. Composed type representation for type CustomerEventSelectionInput
     * @param CustomerEventSelectionInput|null $value Value to set for the CustomerEventSelectionInput property.
    */
    public function setCustomerEventSelectionInput(?CustomerEventSelectionInput $value): void {
        $this->getBackingStore()->set('customerEventSelectionInput', $value);
    }

    /**
     * Sets the InstanceActivityEventSelectionInput property value. Composed type representation for type InstanceActivityEventSelectionInput
     * @param InstanceActivityEventSelectionInput|null $value Value to set for the InstanceActivityEventSelectionInput property.
    */
    public function setInstanceActivityEventSelectionInput(?InstanceActivityEventSelectionInput $value): void {
        $this->getBackingStore()->set('instanceActivityEventSelectionInput', $value);
    }

    /**
     * Sets the RuleSystemEventSelectionInput property value. Composed type representation for type RuleSystemEventSelectionInput
     * @param RuleSystemEventSelectionInput|null $value Value to set for the RuleSystemEventSelectionInput property.
    */
    public function setRuleSystemEventSelectionInput(?RuleSystemEventSelectionInput $value): void {
        $this->getBackingStore()->set('ruleSystemEventSelectionInput', $value);
    }

}
