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
 * Composed type wrapper for classes PresenceTestInput, TextTestInput
*/
class AttributeTestInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AttributeTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AttributeTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AttributeTestInput {
        $result = new AttributeTestInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('presence' === $mappingValue) {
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getPresenceTestInput() !== null) {
            return $this->getPresenceTestInput()->getFieldDeserializers();
        } else if ($this->getTextTestInput() !== null) {
            return $this->getTextTestInput()->getFieldDeserializers();
        }
        return [];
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
        if ($this->getPresenceTestInput() !== null) {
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
