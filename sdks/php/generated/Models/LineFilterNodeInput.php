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
 * Composed type wrapper for classes LineFilterInput, LineFilterPropertyLeafInput
*/
class LineFilterNodeInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new LineFilterNodeInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return LineFilterNodeInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): LineFilterNodeInput {
        $result = new LineFilterNodeInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('group' === $mappingValue) {
                $result->setLineFilterInput(new LineFilterInput());
            } else if ('property' === $mappingValue) {
                $result->setLineFilterPropertyLeafInput(new LineFilterPropertyLeafInput());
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
        if ($this->getLineFilterInput() !== null) {
            return $this->getLineFilterInput()->getFieldDeserializers();
        } else if ($this->getLineFilterPropertyLeafInput() !== null) {
            return $this->getLineFilterPropertyLeafInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the LineFilterInput property value. Composed type representation for type LineFilterInput
     * @return LineFilterInput|null
    */
    public function getLineFilterInput(): ?LineFilterInput {
        $val = $this->getBackingStore()->get('lineFilterInput');
        if (is_null($val) || $val instanceof LineFilterInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lineFilterInput'");
    }

    /**
     * Gets the LineFilterPropertyLeafInput property value. Composed type representation for type LineFilterPropertyLeafInput
     * @return LineFilterPropertyLeafInput|null
    */
    public function getLineFilterPropertyLeafInput(): ?LineFilterPropertyLeafInput {
        $val = $this->getBackingStore()->get('lineFilterPropertyLeafInput');
        if (is_null($val) || $val instanceof LineFilterPropertyLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lineFilterPropertyLeafInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getLineFilterInput() !== null) {
            $writer->writeObjectValue(null, $this->getLineFilterInput());
        } else if ($this->getLineFilterPropertyLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getLineFilterPropertyLeafInput());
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
     * Sets the LineFilterInput property value. Composed type representation for type LineFilterInput
     * @param LineFilterInput|null $value Value to set for the LineFilterInput property.
    */
    public function setLineFilterInput(?LineFilterInput $value): void {
        $this->getBackingStore()->set('lineFilterInput', $value);
    }

    /**
     * Sets the LineFilterPropertyLeafInput property value. Composed type representation for type LineFilterPropertyLeafInput
     * @param LineFilterPropertyLeafInput|null $value Value to set for the LineFilterPropertyLeafInput property.
    */
    public function setLineFilterPropertyLeafInput(?LineFilterPropertyLeafInput $value): void {
        $this->getBackingStore()->set('lineFilterPropertyLeafInput', $value);
    }

}
