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
 * Composed type wrapper for classes EmailDeliveryWebhookData_sendingDomainMember1, string
*/
class EmailDeliveryWebhookData_sendingDomain implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EmailDeliveryWebhookData_sendingDomain and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EmailDeliveryWebhookData_sendingDomain
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EmailDeliveryWebhookData_sendingDomain {
        $result = new EmailDeliveryWebhookData_sendingDomain();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setEmailDeliveryWebhookDataSendingDomainMember1(new EmailDeliveryWebhookData_sendingDomainMember1());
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
     * Gets the EmailDeliveryWebhookData_sendingDomainMember1 property value. Composed type representation for type EmailDeliveryWebhookData_sendingDomainMember1
     * @return EmailDeliveryWebhookData_sendingDomainMember1|null
    */
    public function getEmailDeliveryWebhookDataSendingDomainMember1(): ?EmailDeliveryWebhookData_sendingDomainMember1 {
        $val = $this->getBackingStore()->get('emailDeliveryWebhookData_sendingDomainMember1');
        if (is_null($val) || $val instanceof EmailDeliveryWebhookData_sendingDomainMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'emailDeliveryWebhookData_sendingDomainMember1'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getEmailDeliveryWebhookDataSendingDomainMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getEmailDeliveryWebhookDataSendingDomainMember1());
        }
        return [];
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
            $writer->writeObjectValue(null, $this->getEmailDeliveryWebhookDataSendingDomainMember1());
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
     * Sets the EmailDeliveryWebhookData_sendingDomainMember1 property value. Composed type representation for type EmailDeliveryWebhookData_sendingDomainMember1
     * @param EmailDeliveryWebhookData_sendingDomainMember1|null $value Value to set for the EmailDeliveryWebhookData_sendingDomainMember1 property.
    */
    public function setEmailDeliveryWebhookDataSendingDomainMember1(?EmailDeliveryWebhookData_sendingDomainMember1 $value): void {
        $this->getBackingStore()->set('emailDeliveryWebhookData_sendingDomainMember1', $value);
    }

    /**
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

}
