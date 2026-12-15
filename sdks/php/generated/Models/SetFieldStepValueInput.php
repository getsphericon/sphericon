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
 * Composed type wrapper for classes SetFieldClearInput, SetFieldLiteralInput, SetFieldStepPropertyInput
*/
class SetFieldStepValueInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SetFieldStepValueInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SetFieldStepValueInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SetFieldStepValueInput {
        $result = new SetFieldStepValueInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('clear' === $mappingValue) {
                $result->setSetFieldClearInput(new SetFieldClearInput());
            } else if ('literal' === $mappingValue) {
                $result->setSetFieldLiteralInput(new SetFieldLiteralInput());
            } else if ('property' === $mappingValue) {
                $result->setSetFieldStepPropertyInput(new SetFieldStepPropertyInput());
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
        if ($this->getSetFieldClearInput() !== null) {
            return $this->getSetFieldClearInput()->getFieldDeserializers();
        } else if ($this->getSetFieldLiteralInput() !== null) {
            return $this->getSetFieldLiteralInput()->getFieldDeserializers();
        } else if ($this->getSetFieldStepPropertyInput() !== null) {
            return $this->getSetFieldStepPropertyInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the SetFieldClearInput property value. Composed type representation for type SetFieldClearInput
     * @return SetFieldClearInput|null
    */
    public function getSetFieldClearInput(): ?SetFieldClearInput {
        $val = $this->getBackingStore()->get('setFieldClearInput');
        if (is_null($val) || $val instanceof SetFieldClearInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setFieldClearInput'");
    }

    /**
     * Gets the SetFieldLiteralInput property value. Composed type representation for type SetFieldLiteralInput
     * @return SetFieldLiteralInput|null
    */
    public function getSetFieldLiteralInput(): ?SetFieldLiteralInput {
        $val = $this->getBackingStore()->get('setFieldLiteralInput');
        if (is_null($val) || $val instanceof SetFieldLiteralInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setFieldLiteralInput'");
    }

    /**
     * Gets the SetFieldStepPropertyInput property value. Composed type representation for type SetFieldStepPropertyInput
     * @return SetFieldStepPropertyInput|null
    */
    public function getSetFieldStepPropertyInput(): ?SetFieldStepPropertyInput {
        $val = $this->getBackingStore()->get('setFieldStepPropertyInput');
        if (is_null($val) || $val instanceof SetFieldStepPropertyInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setFieldStepPropertyInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getSetFieldClearInput() !== null) {
            $writer->writeObjectValue(null, $this->getSetFieldClearInput());
        } else if ($this->getSetFieldLiteralInput() !== null) {
            $writer->writeObjectValue(null, $this->getSetFieldLiteralInput());
        } else if ($this->getSetFieldStepPropertyInput() !== null) {
            $writer->writeObjectValue(null, $this->getSetFieldStepPropertyInput());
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
     * Sets the SetFieldClearInput property value. Composed type representation for type SetFieldClearInput
     * @param SetFieldClearInput|null $value Value to set for the SetFieldClearInput property.
    */
    public function setSetFieldClearInput(?SetFieldClearInput $value): void {
        $this->getBackingStore()->set('setFieldClearInput', $value);
    }

    /**
     * Sets the SetFieldLiteralInput property value. Composed type representation for type SetFieldLiteralInput
     * @param SetFieldLiteralInput|null $value Value to set for the SetFieldLiteralInput property.
    */
    public function setSetFieldLiteralInput(?SetFieldLiteralInput $value): void {
        $this->getBackingStore()->set('setFieldLiteralInput', $value);
    }

    /**
     * Sets the SetFieldStepPropertyInput property value. Composed type representation for type SetFieldStepPropertyInput
     * @param SetFieldStepPropertyInput|null $value Value to set for the SetFieldStepPropertyInput property.
    */
    public function setSetFieldStepPropertyInput(?SetFieldStepPropertyInput $value): void {
        $this->getBackingStore()->set('setFieldStepPropertyInput', $value);
    }

}
