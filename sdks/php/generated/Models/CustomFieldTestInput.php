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
 * Composed type wrapper for classes MomentTestInput, NumberTestInput, PresenceTestInput, TextTestInput, WithinLastTestInput
*/
class CustomFieldTestInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CustomFieldTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CustomFieldTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CustomFieldTestInput {
        $result = new CustomFieldTestInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('moment' === $mappingValue) {
                $result->setMomentTestInput(new MomentTestInput());
            } else if ('number' === $mappingValue) {
                $result->setNumberTestInput(new NumberTestInput());
            } else if ('presence' === $mappingValue) {
                $result->setPresenceTestInput(new PresenceTestInput());
            } else if ('text' === $mappingValue) {
                $result->setTextTestInput(new TextTestInput());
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
        } else if ($this->getNumberTestInput() !== null) {
            return $this->getNumberTestInput()->getFieldDeserializers();
        } else if ($this->getPresenceTestInput() !== null) {
            return $this->getPresenceTestInput()->getFieldDeserializers();
        } else if ($this->getTextTestInput() !== null) {
            return $this->getTextTestInput()->getFieldDeserializers();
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
        } else if ($this->getNumberTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getNumberTestInput());
        } else if ($this->getPresenceTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getPresenceTestInput());
        } else if ($this->getTextTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getTextTestInput());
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

    /**
     * Sets the WithinLastTestInput property value. Composed type representation for type WithinLastTestInput
     * @param WithinLastTestInput|null $value Value to set for the WithinLastTestInput property.
    */
    public function setWithinLastTestInput(?WithinLastTestInput $value): void {
        $this->getBackingStore()->set('withinLastTestInput', $value);
    }

}
