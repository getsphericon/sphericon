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
 * Composed type wrapper for classes ElementFilterInput, ElementPropertyLeafInput
*/
class ElementFilterNodeInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ElementFilterNodeInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ElementFilterNodeInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ElementFilterNodeInput {
        $result = new ElementFilterNodeInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('group' === $mappingValue) {
                $result->setElementFilterInput(new ElementFilterInput());
            } else if ('property' === $mappingValue) {
                $result->setElementPropertyLeafInput(new ElementPropertyLeafInput());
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
     * Gets the ElementFilterInput property value. Composed type representation for type ElementFilterInput
     * @return ElementFilterInput|null
    */
    public function getElementFilterInput(): ?ElementFilterInput {
        $val = $this->getBackingStore()->get('elementFilterInput');
        if (is_null($val) || $val instanceof ElementFilterInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'elementFilterInput'");
    }

    /**
     * Gets the ElementPropertyLeafInput property value. Composed type representation for type ElementPropertyLeafInput
     * @return ElementPropertyLeafInput|null
    */
    public function getElementPropertyLeafInput(): ?ElementPropertyLeafInput {
        $val = $this->getBackingStore()->get('elementPropertyLeafInput');
        if (is_null($val) || $val instanceof ElementPropertyLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'elementPropertyLeafInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getElementFilterInput() !== null) {
            return $this->getElementFilterInput()->getFieldDeserializers();
        } else if ($this->getElementPropertyLeafInput() !== null) {
            return $this->getElementPropertyLeafInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getElementFilterInput() !== null) {
            $writer->writeObjectValue(null, $this->getElementFilterInput());
        } else if ($this->getElementPropertyLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getElementPropertyLeafInput());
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
     * Sets the ElementFilterInput property value. Composed type representation for type ElementFilterInput
     * @param ElementFilterInput|null $value Value to set for the ElementFilterInput property.
    */
    public function setElementFilterInput(?ElementFilterInput $value): void {
        $this->getBackingStore()->set('elementFilterInput', $value);
    }

    /**
     * Sets the ElementPropertyLeafInput property value. Composed type representation for type ElementPropertyLeafInput
     * @param ElementPropertyLeafInput|null $value Value to set for the ElementPropertyLeafInput property.
    */
    public function setElementPropertyLeafInput(?ElementPropertyLeafInput $value): void {
        $this->getBackingStore()->set('elementPropertyLeafInput', $value);
    }

}
