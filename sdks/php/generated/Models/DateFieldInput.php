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
 * Composed type wrapper for classes BirthdayDateFieldInput, CustomFieldDateFieldInput
*/
class DateFieldInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new DateFieldInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return DateFieldInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): DateFieldInput {
        $result = new DateFieldInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('birthday' === $mappingValue) {
                $result->setBirthdayDateFieldInput(new BirthdayDateFieldInput());
            } else if ('customField' === $mappingValue) {
                $result->setCustomFieldDateFieldInput(new CustomFieldDateFieldInput());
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
     * Gets the BirthdayDateFieldInput property value. Composed type representation for type BirthdayDateFieldInput
     * @return BirthdayDateFieldInput|null
    */
    public function getBirthdayDateFieldInput(): ?BirthdayDateFieldInput {
        $val = $this->getBackingStore()->get('birthdayDateFieldInput');
        if (is_null($val) || $val instanceof BirthdayDateFieldInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'birthdayDateFieldInput'");
    }

    /**
     * Gets the CustomFieldDateFieldInput property value. Composed type representation for type CustomFieldDateFieldInput
     * @return CustomFieldDateFieldInput|null
    */
    public function getCustomFieldDateFieldInput(): ?CustomFieldDateFieldInput {
        $val = $this->getBackingStore()->get('customFieldDateFieldInput');
        if (is_null($val) || $val instanceof CustomFieldDateFieldInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'customFieldDateFieldInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getBirthdayDateFieldInput() !== null) {
            return $this->getBirthdayDateFieldInput()->getFieldDeserializers();
        } else if ($this->getCustomFieldDateFieldInput() !== null) {
            return $this->getCustomFieldDateFieldInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getBirthdayDateFieldInput() !== null) {
            $writer->writeObjectValue(null, $this->getBirthdayDateFieldInput());
        } else if ($this->getCustomFieldDateFieldInput() !== null) {
            $writer->writeObjectValue(null, $this->getCustomFieldDateFieldInput());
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
     * Sets the BirthdayDateFieldInput property value. Composed type representation for type BirthdayDateFieldInput
     * @param BirthdayDateFieldInput|null $value Value to set for the BirthdayDateFieldInput property.
    */
    public function setBirthdayDateFieldInput(?BirthdayDateFieldInput $value): void {
        $this->getBackingStore()->set('birthdayDateFieldInput', $value);
    }

    /**
     * Sets the CustomFieldDateFieldInput property value. Composed type representation for type CustomFieldDateFieldInput
     * @param CustomFieldDateFieldInput|null $value Value to set for the CustomFieldDateFieldInput property.
    */
    public function setCustomFieldDateFieldInput(?CustomFieldDateFieldInput $value): void {
        $this->getBackingStore()->set('customFieldDateFieldInput', $value);
    }

}
