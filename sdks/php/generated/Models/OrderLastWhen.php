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
 * Composed type wrapper for classes MomentTest, WithinLastTest
*/
class OrderLastWhen implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OrderLastWhen and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OrderLastWhen
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OrderLastWhen {
        $result = new OrderLastWhen();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('moment' === $mappingValue) {
                $result->setMomentTest(new MomentTest());
            } else if ('withinLast' === $mappingValue) {
                $result->setWithinLastTest(new WithinLastTest());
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
        if ($this->getMomentTest() !== null) {
            return $this->getMomentTest()->getFieldDeserializers();
        } else if ($this->getWithinLastTest() !== null) {
            return $this->getWithinLastTest()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the MomentTest property value. Composed type representation for type MomentTest
     * @return MomentTest|null
    */
    public function getMomentTest(): ?MomentTest {
        $val = $this->getBackingStore()->get('momentTest');
        if (is_null($val) || $val instanceof MomentTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'momentTest'");
    }

    /**
     * Gets the WithinLastTest property value. Composed type representation for type WithinLastTest
     * @return WithinLastTest|null
    */
    public function getWithinLastTest(): ?WithinLastTest {
        $val = $this->getBackingStore()->get('withinLastTest');
        if (is_null($val) || $val instanceof WithinLastTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'withinLastTest'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getMomentTest() !== null) {
            $writer->writeObjectValue(null, $this->getMomentTest());
        } else if ($this->getWithinLastTest() !== null) {
            $writer->writeObjectValue(null, $this->getWithinLastTest());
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
     * Sets the MomentTest property value. Composed type representation for type MomentTest
     * @param MomentTest|null $value Value to set for the MomentTest property.
    */
    public function setMomentTest(?MomentTest $value): void {
        $this->getBackingStore()->set('momentTest', $value);
    }

    /**
     * Sets the WithinLastTest property value. Composed type representation for type WithinLastTest
     * @param WithinLastTest|null $value Value to set for the WithinLastTest property.
    */
    public function setWithinLastTest(?WithinLastTest $value): void {
        $this->getBackingStore()->set('withinLastTest', $value);
    }

}
