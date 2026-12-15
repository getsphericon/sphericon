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
 * Composed type wrapper for classes SetFieldClear, SetFieldLiteral, SetFieldProperty
*/
class SetFieldValue implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SetFieldValue and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SetFieldValue
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SetFieldValue {
        $result = new SetFieldValue();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('clear' === $mappingValue) {
                $result->setSetFieldClear(new SetFieldClear());
            } else if ('literal' === $mappingValue) {
                $result->setSetFieldLiteral(new SetFieldLiteral());
            } else if ('property' === $mappingValue) {
                $result->setSetFieldProperty(new SetFieldProperty());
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
        if ($this->getSetFieldClear() !== null) {
            return $this->getSetFieldClear()->getFieldDeserializers();
        } else if ($this->getSetFieldLiteral() !== null) {
            return $this->getSetFieldLiteral()->getFieldDeserializers();
        } else if ($this->getSetFieldProperty() !== null) {
            return $this->getSetFieldProperty()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the SetFieldClear property value. Composed type representation for type SetFieldClear
     * @return SetFieldClear|null
    */
    public function getSetFieldClear(): ?SetFieldClear {
        $val = $this->getBackingStore()->get('setFieldClear');
        if (is_null($val) || $val instanceof SetFieldClear) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setFieldClear'");
    }

    /**
     * Gets the SetFieldLiteral property value. Composed type representation for type SetFieldLiteral
     * @return SetFieldLiteral|null
    */
    public function getSetFieldLiteral(): ?SetFieldLiteral {
        $val = $this->getBackingStore()->get('setFieldLiteral');
        if (is_null($val) || $val instanceof SetFieldLiteral) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setFieldLiteral'");
    }

    /**
     * Gets the SetFieldProperty property value. Composed type representation for type SetFieldProperty
     * @return SetFieldProperty|null
    */
    public function getSetFieldProperty(): ?SetFieldProperty {
        $val = $this->getBackingStore()->get('setFieldProperty');
        if (is_null($val) || $val instanceof SetFieldProperty) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setFieldProperty'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getSetFieldClear() !== null) {
            $writer->writeObjectValue(null, $this->getSetFieldClear());
        } else if ($this->getSetFieldLiteral() !== null) {
            $writer->writeObjectValue(null, $this->getSetFieldLiteral());
        } else if ($this->getSetFieldProperty() !== null) {
            $writer->writeObjectValue(null, $this->getSetFieldProperty());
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
     * Sets the SetFieldClear property value. Composed type representation for type SetFieldClear
     * @param SetFieldClear|null $value Value to set for the SetFieldClear property.
    */
    public function setSetFieldClear(?SetFieldClear $value): void {
        $this->getBackingStore()->set('setFieldClear', $value);
    }

    /**
     * Sets the SetFieldLiteral property value. Composed type representation for type SetFieldLiteral
     * @param SetFieldLiteral|null $value Value to set for the SetFieldLiteral property.
    */
    public function setSetFieldLiteral(?SetFieldLiteral $value): void {
        $this->getBackingStore()->set('setFieldLiteral', $value);
    }

    /**
     * Sets the SetFieldProperty property value. Composed type representation for type SetFieldProperty
     * @param SetFieldProperty|null $value Value to set for the SetFieldProperty property.
    */
    public function setSetFieldProperty(?SetFieldProperty $value): void {
        $this->getBackingStore()->set('setFieldProperty', $value);
    }

}
