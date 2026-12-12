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
 * Composed type wrapper for classes OrderCountTestInput, OrderLastTestInput, OrderRevenueTestInput
*/
class OrderTestInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OrderTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OrderTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OrderTestInput {
        $result = new OrderTestInput();
        $mappingValueNode = $parseNode->getChildNode("measure");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('count' === $mappingValue) {
                $result->setOrderCountTestInput(new OrderCountTestInput());
            } else if ('last' === $mappingValue) {
                $result->setOrderLastTestInput(new OrderLastTestInput());
            } else if ('revenue' === $mappingValue) {
                $result->setOrderRevenueTestInput(new OrderRevenueTestInput());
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
        if ($this->getOrderCountTestInput() !== null) {
            return $this->getOrderCountTestInput()->getFieldDeserializers();
        } else if ($this->getOrderLastTestInput() !== null) {
            return $this->getOrderLastTestInput()->getFieldDeserializers();
        } else if ($this->getOrderRevenueTestInput() !== null) {
            return $this->getOrderRevenueTestInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the OrderCountTestInput property value. Composed type representation for type OrderCountTestInput
     * @return OrderCountTestInput|null
    */
    public function getOrderCountTestInput(): ?OrderCountTestInput {
        $val = $this->getBackingStore()->get('orderCountTestInput');
        if (is_null($val) || $val instanceof OrderCountTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'orderCountTestInput'");
    }

    /**
     * Gets the OrderLastTestInput property value. Composed type representation for type OrderLastTestInput
     * @return OrderLastTestInput|null
    */
    public function getOrderLastTestInput(): ?OrderLastTestInput {
        $val = $this->getBackingStore()->get('orderLastTestInput');
        if (is_null($val) || $val instanceof OrderLastTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'orderLastTestInput'");
    }

    /**
     * Gets the OrderRevenueTestInput property value. Composed type representation for type OrderRevenueTestInput
     * @return OrderRevenueTestInput|null
    */
    public function getOrderRevenueTestInput(): ?OrderRevenueTestInput {
        $val = $this->getBackingStore()->get('orderRevenueTestInput');
        if (is_null($val) || $val instanceof OrderRevenueTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'orderRevenueTestInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getOrderCountTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getOrderCountTestInput());
        } else if ($this->getOrderLastTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getOrderLastTestInput());
        } else if ($this->getOrderRevenueTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getOrderRevenueTestInput());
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
     * Sets the OrderCountTestInput property value. Composed type representation for type OrderCountTestInput
     * @param OrderCountTestInput|null $value Value to set for the OrderCountTestInput property.
    */
    public function setOrderCountTestInput(?OrderCountTestInput $value): void {
        $this->getBackingStore()->set('orderCountTestInput', $value);
    }

    /**
     * Sets the OrderLastTestInput property value. Composed type representation for type OrderLastTestInput
     * @param OrderLastTestInput|null $value Value to set for the OrderLastTestInput property.
    */
    public function setOrderLastTestInput(?OrderLastTestInput $value): void {
        $this->getBackingStore()->set('orderLastTestInput', $value);
    }

    /**
     * Sets the OrderRevenueTestInput property value. Composed type representation for type OrderRevenueTestInput
     * @param OrderRevenueTestInput|null $value Value to set for the OrderRevenueTestInput property.
    */
    public function setOrderRevenueTestInput(?OrderRevenueTestInput $value): void {
        $this->getBackingStore()->set('orderRevenueTestInput', $value);
    }

}
