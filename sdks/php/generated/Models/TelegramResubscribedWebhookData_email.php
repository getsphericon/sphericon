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
 * Composed type wrapper for classes string, TelegramResubscribedWebhookData_emailMember1
*/
class TelegramResubscribedWebhookData_email implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TelegramResubscribedWebhookData_email and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TelegramResubscribedWebhookData_email
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TelegramResubscribedWebhookData_email {
        $result = new TelegramResubscribedWebhookData_email();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setTelegramResubscribedWebhookDataEmailMember1(new TelegramResubscribedWebhookData_emailMember1());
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
        if ($this->getTelegramResubscribedWebhookDataEmailMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getTelegramResubscribedWebhookDataEmailMember1());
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
     * Gets the TelegramResubscribedWebhookData_emailMember1 property value. Composed type representation for type TelegramResubscribedWebhookData_emailMember1
     * @return TelegramResubscribedWebhookData_emailMember1|null
    */
    public function getTelegramResubscribedWebhookDataEmailMember1(): ?TelegramResubscribedWebhookData_emailMember1 {
        $val = $this->getBackingStore()->get('telegramResubscribedWebhookData_emailMember1');
        if (is_null($val) || $val instanceof TelegramResubscribedWebhookData_emailMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'telegramResubscribedWebhookData_emailMember1'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getString() !== null) {
            $writer->writeStringValue(null, $this->getString());
        } else {
            $writer->writeObjectValue(null, $this->getTelegramResubscribedWebhookDataEmailMember1());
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
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

    /**
     * Sets the TelegramResubscribedWebhookData_emailMember1 property value. Composed type representation for type TelegramResubscribedWebhookData_emailMember1
     * @param TelegramResubscribedWebhookData_emailMember1|null $value Value to set for the TelegramResubscribedWebhookData_emailMember1 property.
    */
    public function setTelegramResubscribedWebhookDataEmailMember1(?TelegramResubscribedWebhookData_emailMember1 $value): void {
        $this->getBackingStore()->set('telegramResubscribedWebhookData_emailMember1', $value);
    }

}
