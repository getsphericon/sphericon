<?php

namespace Sphericon\Generated\Broadcasts\Item;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Sphericon\Generated\Models\EmailBroadcastResource;
use Sphericon\Generated\Models\SmsBroadcastResource;
use Sphericon\Generated\Models\TelegramBroadcastResource;

/**
 * Composed type wrapper for classes EmailBroadcastResource, SmsBroadcastResource, TelegramBroadcastResource
*/
class BroadcastResource implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BroadcastResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BroadcastResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BroadcastResource {
        $result = new BroadcastResource();
        $mappingValueNode = $parseNode->getChildNode("channel");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('email' === $mappingValue) {
                $result->setEmailBroadcastResource(new EmailBroadcastResource());
            } else if ('sms' === $mappingValue) {
                $result->setSmsBroadcastResource(new SmsBroadcastResource());
            } else if ('telegram' === $mappingValue) {
                $result->setTelegramBroadcastResource(new TelegramBroadcastResource());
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
     * Gets the EmailBroadcastResource property value. Composed type representation for type EmailBroadcastResource
     * @return EmailBroadcastResource|null
    */
    public function getEmailBroadcastResource(): ?EmailBroadcastResource {
        $val = $this->getBackingStore()->get('emailBroadcastResource');
        if (is_null($val) || $val instanceof EmailBroadcastResource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'emailBroadcastResource'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getEmailBroadcastResource() !== null) {
            return $this->getEmailBroadcastResource()->getFieldDeserializers();
        } else if ($this->getSmsBroadcastResource() !== null) {
            return $this->getSmsBroadcastResource()->getFieldDeserializers();
        } else if ($this->getTelegramBroadcastResource() !== null) {
            return $this->getTelegramBroadcastResource()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the SmsBroadcastResource property value. Composed type representation for type SmsBroadcastResource
     * @return SmsBroadcastResource|null
    */
    public function getSmsBroadcastResource(): ?SmsBroadcastResource {
        $val = $this->getBackingStore()->get('smsBroadcastResource');
        if (is_null($val) || $val instanceof SmsBroadcastResource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'smsBroadcastResource'");
    }

    /**
     * Gets the TelegramBroadcastResource property value. Composed type representation for type TelegramBroadcastResource
     * @return TelegramBroadcastResource|null
    */
    public function getTelegramBroadcastResource(): ?TelegramBroadcastResource {
        $val = $this->getBackingStore()->get('telegramBroadcastResource');
        if (is_null($val) || $val instanceof TelegramBroadcastResource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'telegramBroadcastResource'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getEmailBroadcastResource() !== null) {
            $writer->writeObjectValue(null, $this->getEmailBroadcastResource());
        } else if ($this->getSmsBroadcastResource() !== null) {
            $writer->writeObjectValue(null, $this->getSmsBroadcastResource());
        } else if ($this->getTelegramBroadcastResource() !== null) {
            $writer->writeObjectValue(null, $this->getTelegramBroadcastResource());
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
     * Sets the EmailBroadcastResource property value. Composed type representation for type EmailBroadcastResource
     * @param EmailBroadcastResource|null $value Value to set for the EmailBroadcastResource property.
    */
    public function setEmailBroadcastResource(?EmailBroadcastResource $value): void {
        $this->getBackingStore()->set('emailBroadcastResource', $value);
    }

    /**
     * Sets the SmsBroadcastResource property value. Composed type representation for type SmsBroadcastResource
     * @param SmsBroadcastResource|null $value Value to set for the SmsBroadcastResource property.
    */
    public function setSmsBroadcastResource(?SmsBroadcastResource $value): void {
        $this->getBackingStore()->set('smsBroadcastResource', $value);
    }

    /**
     * Sets the TelegramBroadcastResource property value. Composed type representation for type TelegramBroadcastResource
     * @param TelegramBroadcastResource|null $value Value to set for the TelegramBroadcastResource property.
    */
    public function setTelegramBroadcastResource(?TelegramBroadcastResource $value): void {
        $this->getBackingStore()->set('telegramBroadcastResource', $value);
    }

}
