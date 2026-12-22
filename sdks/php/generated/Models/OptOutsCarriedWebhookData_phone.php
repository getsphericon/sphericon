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

/**
 * Composed type wrapper for classes OptOutsCarriedWebhookData_phoneMember1, string
*/
class OptOutsCarriedWebhookData_phone implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OptOutsCarriedWebhookData_phone and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OptOutsCarriedWebhookData_phone
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OptOutsCarriedWebhookData_phone {
        $result = new OptOutsCarriedWebhookData_phone();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setOptOutsCarriedWebhookDataPhoneMember1(new OptOutsCarriedWebhookData_phoneMember1());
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
        if ($this->getOptOutsCarriedWebhookDataPhoneMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getOptOutsCarriedWebhookDataPhoneMember1());
        }
        return [];
    }

    /**
     * Gets the OptOutsCarriedWebhookData_phoneMember1 property value. Composed type representation for type OptOutsCarriedWebhookData_phoneMember1
     * @return OptOutsCarriedWebhookData_phoneMember1|null
    */
    public function getOptOutsCarriedWebhookDataPhoneMember1(): ?OptOutsCarriedWebhookData_phoneMember1 {
        $val = $this->getBackingStore()->get('optOutsCarriedWebhookData_phoneMember1');
        if (is_null($val) || $val instanceof OptOutsCarriedWebhookData_phoneMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'optOutsCarriedWebhookData_phoneMember1'");
    }

    /**
     * Gets the string property value. Composed type representation for type string
     * @return string|null
    */
    public function getString(): ?string {
        $val = $this->getBackingStore()->get('string');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'string'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getString() !== null) {
            $writer->writeStringValue(null, $this->getString());
        } else {
            $writer->writeObjectValue(null, $this->getOptOutsCarriedWebhookDataPhoneMember1());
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
     * Sets the OptOutsCarriedWebhookData_phoneMember1 property value. Composed type representation for type OptOutsCarriedWebhookData_phoneMember1
     * @param OptOutsCarriedWebhookData_phoneMember1|null $value Value to set for the OptOutsCarriedWebhookData_phoneMember1 property.
    */
    public function setOptOutsCarriedWebhookDataPhoneMember1(?OptOutsCarriedWebhookData_phoneMember1 $value): void {
        $this->getBackingStore()->set('optOutsCarriedWebhookData_phoneMember1', $value);
    }

    /**
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

}
