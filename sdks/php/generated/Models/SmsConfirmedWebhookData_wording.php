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
 * Composed type wrapper for classes SmsConfirmedWebhookData_wordingMember1, string
*/
class SmsConfirmedWebhookData_wording implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SmsConfirmedWebhookData_wording and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SmsConfirmedWebhookData_wording
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SmsConfirmedWebhookData_wording {
        $result = new SmsConfirmedWebhookData_wording();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setSmsConfirmedWebhookDataWordingMember1(new SmsConfirmedWebhookData_wordingMember1());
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
        if ($this->getSmsConfirmedWebhookDataWordingMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getSmsConfirmedWebhookDataWordingMember1());
        }
        return [];
    }

    /**
     * Gets the SmsConfirmedWebhookData_wordingMember1 property value. Composed type representation for type SmsConfirmedWebhookData_wordingMember1
     * @return SmsConfirmedWebhookData_wordingMember1|null
    */
    public function getSmsConfirmedWebhookDataWordingMember1(): ?SmsConfirmedWebhookData_wordingMember1 {
        $val = $this->getBackingStore()->get('smsConfirmedWebhookData_wordingMember1');
        if (is_null($val) || $val instanceof SmsConfirmedWebhookData_wordingMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'smsConfirmedWebhookData_wordingMember1'");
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
            $writer->writeObjectValue(null, $this->getSmsConfirmedWebhookDataWordingMember1());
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
     * Sets the SmsConfirmedWebhookData_wordingMember1 property value. Composed type representation for type SmsConfirmedWebhookData_wordingMember1
     * @param SmsConfirmedWebhookData_wordingMember1|null $value Value to set for the SmsConfirmedWebhookData_wordingMember1 property.
    */
    public function setSmsConfirmedWebhookDataWordingMember1(?SmsConfirmedWebhookData_wordingMember1 $value): void {
        $this->getBackingStore()->set('smsConfirmedWebhookData_wordingMember1', $value);
    }

    /**
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

}
