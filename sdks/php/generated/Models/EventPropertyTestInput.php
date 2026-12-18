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
 * Composed type wrapper for classes BooleanPropertyTestInput, ListTestInput, NumberTestInput, PresenceTestInput, TextTestInput
*/
class EventPropertyTestInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventPropertyTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventPropertyTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventPropertyTestInput {
        $result = new EventPropertyTestInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('boolean' === $mappingValue) {
                $result->setBooleanPropertyTestInput(new BooleanPropertyTestInput());
            } else if ('list' === $mappingValue) {
                $result->setListTestInput(new ListTestInput());
            } else if ('number' === $mappingValue) {
                $result->setNumberTestInput(new NumberTestInput());
            } else if ('presence' === $mappingValue) {
                $result->setPresenceTestInput(new PresenceTestInput());
            } else if ('text' === $mappingValue) {
                $result->setTextTestInput(new TextTestInput());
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
     * Gets the BooleanPropertyTestInput property value. Composed type representation for type BooleanPropertyTestInput
     * @return BooleanPropertyTestInput|null
    */
    public function getBooleanPropertyTestInput(): ?BooleanPropertyTestInput {
        $val = $this->getBackingStore()->get('booleanPropertyTestInput');
        if (is_null($val) || $val instanceof BooleanPropertyTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'booleanPropertyTestInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getBooleanPropertyTestInput() !== null) {
            return $this->getBooleanPropertyTestInput()->getFieldDeserializers();
        } else if ($this->getListTestInput() !== null) {
            return $this->getListTestInput()->getFieldDeserializers();
        } else if ($this->getNumberTestInput() !== null) {
            return $this->getNumberTestInput()->getFieldDeserializers();
        } else if ($this->getPresenceTestInput() !== null) {
            return $this->getPresenceTestInput()->getFieldDeserializers();
        } else if ($this->getTextTestInput() !== null) {
            return $this->getTextTestInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the ListTestInput property value. Composed type representation for type ListTestInput
     * @return ListTestInput|null
    */
    public function getListTestInput(): ?ListTestInput {
        $val = $this->getBackingStore()->get('listTestInput');
        if (is_null($val) || $val instanceof ListTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'listTestInput'");
    }

    /**
     * Gets the NumberTestInput property value. Composed type representation for type NumberTestInput
     * @return NumberTestInput|null
    */
    public function getNumberTestInput(): ?NumberTestInput {
        $val = $this->getBackingStore()->get('numberTestInput');
        if (is_null($val) || $val instanceof NumberTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'numberTestInput'");
    }

    /**
     * Gets the PresenceTestInput property value. Composed type representation for type PresenceTestInput
     * @return PresenceTestInput|null
    */
    public function getPresenceTestInput(): ?PresenceTestInput {
        $val = $this->getBackingStore()->get('presenceTestInput');
        if (is_null($val) || $val instanceof PresenceTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'presenceTestInput'");
    }

    /**
     * Gets the TextTestInput property value. Composed type representation for type TextTestInput
     * @return TextTestInput|null
    */
    public function getTextTestInput(): ?TextTestInput {
        $val = $this->getBackingStore()->get('textTestInput');
        if (is_null($val) || $val instanceof TextTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'textTestInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getBooleanPropertyTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getBooleanPropertyTestInput());
        } else if ($this->getListTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getListTestInput());
        } else if ($this->getNumberTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getNumberTestInput());
        } else if ($this->getPresenceTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getPresenceTestInput());
        } else if ($this->getTextTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getTextTestInput());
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
     * Sets the BooleanPropertyTestInput property value. Composed type representation for type BooleanPropertyTestInput
     * @param BooleanPropertyTestInput|null $value Value to set for the BooleanPropertyTestInput property.
    */
    public function setBooleanPropertyTestInput(?BooleanPropertyTestInput $value): void {
        $this->getBackingStore()->set('booleanPropertyTestInput', $value);
    }

    /**
     * Sets the ListTestInput property value. Composed type representation for type ListTestInput
     * @param ListTestInput|null $value Value to set for the ListTestInput property.
    */
    public function setListTestInput(?ListTestInput $value): void {
        $this->getBackingStore()->set('listTestInput', $value);
    }

    /**
     * Sets the NumberTestInput property value. Composed type representation for type NumberTestInput
     * @param NumberTestInput|null $value Value to set for the NumberTestInput property.
    */
    public function setNumberTestInput(?NumberTestInput $value): void {
        $this->getBackingStore()->set('numberTestInput', $value);
    }

    /**
     * Sets the PresenceTestInput property value. Composed type representation for type PresenceTestInput
     * @param PresenceTestInput|null $value Value to set for the PresenceTestInput property.
    */
    public function setPresenceTestInput(?PresenceTestInput $value): void {
        $this->getBackingStore()->set('presenceTestInput', $value);
    }

    /**
     * Sets the TextTestInput property value. Composed type representation for type TextTestInput
     * @param TextTestInput|null $value Value to set for the TextTestInput property.
    */
    public function setTextTestInput(?TextTestInput $value): void {
        $this->getBackingStore()->set('textTestInput', $value);
    }

}
