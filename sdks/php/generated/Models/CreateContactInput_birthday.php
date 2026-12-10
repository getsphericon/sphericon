<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\ParseNodeHelper;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\Date;

/**
 * Composed type wrapper for classes CreateContactInput_birthdayMember1, Date
*/
class CreateContactInput_birthday implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateContactInput_birthday and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateContactInput_birthday
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateContactInput_birthday {
        $result = new CreateContactInput_birthday();
        if ($parseNode->getDateValue() !== null) {
            $result->setDateOnly($parseNode->getDateValue());
        } else {
            $result->setCreateContactInputBirthdayMember1(new CreateContactInput_birthdayMember1());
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
     * Gets the CreateContactInput_birthdayMember1 property value. Composed type representation for type CreateContactInput_birthdayMember1
     * @return CreateContactInput_birthdayMember1|null
    */
    public function getCreateContactInputBirthdayMember1(): ?CreateContactInput_birthdayMember1 {
        $val = $this->getBackingStore()->get('createContactInput_birthdayMember1');
        if (is_null($val) || $val instanceof CreateContactInput_birthdayMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createContactInput_birthdayMember1'");
    }

    /**
     * Gets the DateOnly property value. Composed type representation for type Date
     * @return Date|null
    */
    public function getDateOnly(): ?Date {
        $val = $this->getBackingStore()->get('dateOnly');
        if (is_null($val) || $val instanceof Date) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dateOnly'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getCreateContactInputBirthdayMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getCreateContactInputBirthdayMember1());
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getDateOnly() !== null) {
            $writer->writeDateValue(null, $this->getDateOnly());
        } else {
            $writer->writeObjectValue(null, $this->getCreateContactInputBirthdayMember1());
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
     * Sets the CreateContactInput_birthdayMember1 property value. Composed type representation for type CreateContactInput_birthdayMember1
     * @param CreateContactInput_birthdayMember1|null $value Value to set for the CreateContactInput_birthdayMember1 property.
    */
    public function setCreateContactInputBirthdayMember1(?CreateContactInput_birthdayMember1 $value): void {
        $this->getBackingStore()->set('createContactInput_birthdayMember1', $value);
    }

    /**
     * Sets the DateOnly property value. Composed type representation for type Date
     * @param Date|null $value Value to set for the DateOnly property.
    */
    public function setDateOnly(?Date $value): void {
        $this->getBackingStore()->set('dateOnly', $value);
    }

}
