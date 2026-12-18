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
 * Composed type wrapper for classes BooleanPropertyTest, ListTest, NumberTest, PresenceTest, TextTest
*/
class EventPropertyTest implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventPropertyTest and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventPropertyTest
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventPropertyTest {
        $result = new EventPropertyTest();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('boolean' === $mappingValue) {
                $result->setBooleanPropertyTest(new BooleanPropertyTest());
            } else if ('list' === $mappingValue) {
                $result->setListTest(new ListTest());
            } else if ('number' === $mappingValue) {
                $result->setNumberTest(new NumberTest());
            } else if ('presence' === $mappingValue) {
                $result->setPresenceTest(new PresenceTest());
            } else if ('text' === $mappingValue) {
                $result->setTextTest(new TextTest());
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
     * Gets the BooleanPropertyTest property value. Composed type representation for type BooleanPropertyTest
     * @return BooleanPropertyTest|null
    */
    public function getBooleanPropertyTest(): ?BooleanPropertyTest {
        $val = $this->getBackingStore()->get('booleanPropertyTest');
        if (is_null($val) || $val instanceof BooleanPropertyTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'booleanPropertyTest'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getBooleanPropertyTest() !== null) {
            return $this->getBooleanPropertyTest()->getFieldDeserializers();
        } else if ($this->getListTest() !== null) {
            return $this->getListTest()->getFieldDeserializers();
        } else if ($this->getNumberTest() !== null) {
            return $this->getNumberTest()->getFieldDeserializers();
        } else if ($this->getPresenceTest() !== null) {
            return $this->getPresenceTest()->getFieldDeserializers();
        } else if ($this->getTextTest() !== null) {
            return $this->getTextTest()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the ListTest property value. Composed type representation for type ListTest
     * @return ListTest|null
    */
    public function getListTest(): ?ListTest {
        $val = $this->getBackingStore()->get('listTest');
        if (is_null($val) || $val instanceof ListTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'listTest'");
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getBooleanPropertyTest() !== null) {
            $writer->writeObjectValue(null, $this->getBooleanPropertyTest());
        } else if ($this->getListTest() !== null) {
            $writer->writeObjectValue(null, $this->getListTest());
        } else if ($this->getNumberTest() !== null) {
            $writer->writeObjectValue(null, $this->getNumberTest());
        } else if ($this->getPresenceTest() !== null) {
            $writer->writeObjectValue(null, $this->getPresenceTest());
        } else if ($this->getTextTest() !== null) {
            $writer->writeObjectValue(null, $this->getTextTest());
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
     * Sets the BooleanPropertyTest property value. Composed type representation for type BooleanPropertyTest
     * @param BooleanPropertyTest|null $value Value to set for the BooleanPropertyTest property.
    */
    public function setBooleanPropertyTest(?BooleanPropertyTest $value): void {
        $this->getBackingStore()->set('booleanPropertyTest', $value);
    }

    /**
     * Sets the ListTest property value. Composed type representation for type ListTest
     * @param ListTest|null $value Value to set for the ListTest property.
    */
    public function setListTest(?ListTest $value): void {
        $this->getBackingStore()->set('listTest', $value);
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

}
