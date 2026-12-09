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
 * Composed type wrapper for classes BirthdayDateField, CustomFieldDateField
*/
class DateField implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new DateField and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return DateField
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): DateField {
        $result = new DateField();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('birthday' === $mappingValue) {
                $result->setBirthdayDateField(new BirthdayDateField());
            } else if ('customField' === $mappingValue) {
                $result->setCustomFieldDateField(new CustomFieldDateField());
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
     * Gets the BirthdayDateField property value. Composed type representation for type BirthdayDateField
     * @return BirthdayDateField|null
    */
    public function getBirthdayDateField(): ?BirthdayDateField {
        $val = $this->getBackingStore()->get('birthdayDateField');
        if (is_null($val) || $val instanceof BirthdayDateField) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'birthdayDateField'");
    }

    /**
     * Gets the CustomFieldDateField property value. Composed type representation for type CustomFieldDateField
     * @return CustomFieldDateField|null
    */
    public function getCustomFieldDateField(): ?CustomFieldDateField {
        $val = $this->getBackingStore()->get('customFieldDateField');
        if (is_null($val) || $val instanceof CustomFieldDateField) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'customFieldDateField'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getBirthdayDateField() !== null) {
            return $this->getBirthdayDateField()->getFieldDeserializers();
        } else if ($this->getCustomFieldDateField() !== null) {
            return $this->getCustomFieldDateField()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getBirthdayDateField() !== null) {
            $writer->writeObjectValue(null, $this->getBirthdayDateField());
        } else if ($this->getCustomFieldDateField() !== null) {
            $writer->writeObjectValue(null, $this->getCustomFieldDateField());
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
     * Sets the BirthdayDateField property value. Composed type representation for type BirthdayDateField
     * @param BirthdayDateField|null $value Value to set for the BirthdayDateField property.
    */
    public function setBirthdayDateField(?BirthdayDateField $value): void {
        $this->getBackingStore()->set('birthdayDateField', $value);
    }

    /**
     * Sets the CustomFieldDateField property value. Composed type representation for type CustomFieldDateField
     * @param CustomFieldDateField|null $value Value to set for the CustomFieldDateField property.
    */
    public function setCustomFieldDateField(?CustomFieldDateField $value): void {
        $this->getBackingStore()->set('customFieldDateField', $value);
    }

}
