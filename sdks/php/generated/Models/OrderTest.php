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
 * Composed type wrapper for classes OrderCountTest, OrderLastTest, OrderRevenueTest
*/
class OrderTest implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OrderTest and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OrderTest
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OrderTest {
        $result = new OrderTest();
        $mappingValueNode = $parseNode->getChildNode("measure");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('count' === $mappingValue) {
                $result->setOrderCountTest(new OrderCountTest());
            } else if ('last' === $mappingValue) {
                $result->setOrderLastTest(new OrderLastTest());
            } else if ('revenue' === $mappingValue) {
                $result->setOrderRevenueTest(new OrderRevenueTest());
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
        if ($this->getOrderCountTest() !== null) {
            return $this->getOrderCountTest()->getFieldDeserializers();
        } else if ($this->getOrderLastTest() !== null) {
            return $this->getOrderLastTest()->getFieldDeserializers();
        } else if ($this->getOrderRevenueTest() !== null) {
            return $this->getOrderRevenueTest()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the OrderCountTest property value. Composed type representation for type OrderCountTest
     * @return OrderCountTest|null
    */
    public function getOrderCountTest(): ?OrderCountTest {
        $val = $this->getBackingStore()->get('orderCountTest');
        if (is_null($val) || $val instanceof OrderCountTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'orderCountTest'");
    }

    /**
     * Gets the OrderLastTest property value. Composed type representation for type OrderLastTest
     * @return OrderLastTest|null
    */
    public function getOrderLastTest(): ?OrderLastTest {
        $val = $this->getBackingStore()->get('orderLastTest');
        if (is_null($val) || $val instanceof OrderLastTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'orderLastTest'");
    }

    /**
     * Gets the OrderRevenueTest property value. Composed type representation for type OrderRevenueTest
     * @return OrderRevenueTest|null
    */
    public function getOrderRevenueTest(): ?OrderRevenueTest {
        $val = $this->getBackingStore()->get('orderRevenueTest');
        if (is_null($val) || $val instanceof OrderRevenueTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'orderRevenueTest'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getOrderCountTest() !== null) {
            $writer->writeObjectValue(null, $this->getOrderCountTest());
        } else if ($this->getOrderLastTest() !== null) {
            $writer->writeObjectValue(null, $this->getOrderLastTest());
        } else if ($this->getOrderRevenueTest() !== null) {
            $writer->writeObjectValue(null, $this->getOrderRevenueTest());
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
     * Sets the OrderCountTest property value. Composed type representation for type OrderCountTest
     * @param OrderCountTest|null $value Value to set for the OrderCountTest property.
    */
    public function setOrderCountTest(?OrderCountTest $value): void {
        $this->getBackingStore()->set('orderCountTest', $value);
    }

    /**
     * Sets the OrderLastTest property value. Composed type representation for type OrderLastTest
     * @param OrderLastTest|null $value Value to set for the OrderLastTest property.
    */
    public function setOrderLastTest(?OrderLastTest $value): void {
        $this->getBackingStore()->set('orderLastTest', $value);
    }

    /**
     * Sets the OrderRevenueTest property value. Composed type representation for type OrderRevenueTest
     * @param OrderRevenueTest|null $value Value to set for the OrderRevenueTest property.
    */
    public function setOrderRevenueTest(?OrderRevenueTest $value): void {
        $this->getBackingStore()->set('orderRevenueTest', $value);
    }

}
