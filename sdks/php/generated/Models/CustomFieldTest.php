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
 * Composed type wrapper for classes MomentTest, NumberTest, PresenceTest, TextTest, WithinLastTest
*/
class CustomFieldTest implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CustomFieldTest and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CustomFieldTest
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CustomFieldTest {
        $result = new CustomFieldTest();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('moment' === $mappingValue) {
                $result->setMomentTest(new MomentTest());
            } else if ('number' === $mappingValue) {
                $result->setNumberTest(new NumberTest());
            } else if ('presence' === $mappingValue) {
                $result->setPresenceTest(new PresenceTest());
            } else if ('text' === $mappingValue) {
                $result->setTextTest(new TextTest());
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
        } else if ($this->getNumberTest() !== null) {
            return $this->getNumberTest()->getFieldDeserializers();
        } else if ($this->getPresenceTest() !== null) {
            return $this->getPresenceTest()->getFieldDeserializers();
        } else if ($this->getTextTest() !== null) {
            return $this->getTextTest()->getFieldDeserializers();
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
     * Gets the NumberTest property value. Composed type representation for type NumberTest
     * @return NumberTest|null
    */
    public function getNumberTest(): ?NumberTest {
        $val = $this->getBackingStore()->get('numberTest');
        if (is_null($val) || $val instanceof NumberTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'numberTest'");
    }

    /**
     * Gets the PresenceTest property value. Composed type representation for type PresenceTest
     * @return PresenceTest|null
    */
    public function getPresenceTest(): ?PresenceTest {
        $val = $this->getBackingStore()->get('presenceTest');
        if (is_null($val) || $val instanceof PresenceTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'presenceTest'");
    }

    /**
     * Gets the TextTest property value. Composed type representation for type TextTest
     * @return TextTest|null
    */
    public function getTextTest(): ?TextTest {
        $val = $this->getBackingStore()->get('textTest');
        if (is_null($val) || $val instanceof TextTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'textTest'");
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
        } else if ($this->getNumberTest() !== null) {
            $writer->writeObjectValue(null, $this->getNumberTest());
        } else if ($this->getPresenceTest() !== null) {
            $writer->writeObjectValue(null, $this->getPresenceTest());
        } else if ($this->getTextTest() !== null) {
            $writer->writeObjectValue(null, $this->getTextTest());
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
     * Sets the NumberTest property value. Composed type representation for type NumberTest
     * @param NumberTest|null $value Value to set for the NumberTest property.
    */
    public function setNumberTest(?NumberTest $value): void {
        $this->getBackingStore()->set('numberTest', $value);
    }

    /**
     * Sets the PresenceTest property value. Composed type representation for type PresenceTest
     * @param PresenceTest|null $value Value to set for the PresenceTest property.
    */
    public function setPresenceTest(?PresenceTest $value): void {
        $this->getBackingStore()->set('presenceTest', $value);
    }

    /**
     * Sets the TextTest property value. Composed type representation for type TextTest
     * @param TextTest|null $value Value to set for the TextTest property.
    */
    public function setTextTest(?TextTest $value): void {
        $this->getBackingStore()->set('textTest', $value);
    }

    /**
     * Sets the WithinLastTest property value. Composed type representation for type WithinLastTest
     * @param WithinLastTest|null $value Value to set for the WithinLastTest property.
    */
    public function setWithinLastTest(?WithinLastTest $value): void {
        $this->getBackingStore()->set('withinLastTest', $value);
    }

}
