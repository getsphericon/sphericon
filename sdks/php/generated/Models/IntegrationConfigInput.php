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
 * Composed type wrapper for classes InboxConfigInput, SesCompatibleConfigInput, SesConfigInput, SmtpConfigInput, TelegramConfigInput, TwilioConfigInput
*/
class IntegrationConfigInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new IntegrationConfigInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return IntegrationConfigInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): IntegrationConfigInput {
        $result = new IntegrationConfigInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('inbox' === $mappingValue) {
                $result->setInboxConfigInput(new InboxConfigInput());
            } else if ('sesCompatible' === $mappingValue) {
                $result->setSesCompatibleConfigInput(new SesCompatibleConfigInput());
            } else if ('ses' === $mappingValue) {
                $result->setSesConfigInput(new SesConfigInput());
            } else if ('smtp' === $mappingValue) {
                $result->setSmtpConfigInput(new SmtpConfigInput());
            } else if ('telegram' === $mappingValue) {
                $result->setTelegramConfigInput(new TelegramConfigInput());
            } else if ('twilio' === $mappingValue) {
                $result->setTwilioConfigInput(new TwilioConfigInput());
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
        if ($this->getInboxConfigInput() !== null) {
            return $this->getInboxConfigInput()->getFieldDeserializers();
        } else if ($this->getSesCompatibleConfigInput() !== null) {
            return $this->getSesCompatibleConfigInput()->getFieldDeserializers();
        } else if ($this->getSesConfigInput() !== null) {
            return $this->getSesConfigInput()->getFieldDeserializers();
        } else if ($this->getSmtpConfigInput() !== null) {
            return $this->getSmtpConfigInput()->getFieldDeserializers();
        } else if ($this->getTelegramConfigInput() !== null) {
            return $this->getTelegramConfigInput()->getFieldDeserializers();
        } else if ($this->getTwilioConfigInput() !== null) {
            return $this->getTwilioConfigInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the InboxConfigInput property value. Composed type representation for type InboxConfigInput
     * @return InboxConfigInput|null
    */
    public function getInboxConfigInput(): ?InboxConfigInput {
        $val = $this->getBackingStore()->get('inboxConfigInput');
        if (is_null($val) || $val instanceof InboxConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'inboxConfigInput'");
    }

    /**
     * Gets the SesCompatibleConfigInput property value. Composed type representation for type SesCompatibleConfigInput
     * @return SesCompatibleConfigInput|null
    */
    public function getSesCompatibleConfigInput(): ?SesCompatibleConfigInput {
        $val = $this->getBackingStore()->get('sesCompatibleConfigInput');
        if (is_null($val) || $val instanceof SesCompatibleConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sesCompatibleConfigInput'");
    }

    /**
     * Gets the SesConfigInput property value. Composed type representation for type SesConfigInput
     * @return SesConfigInput|null
    */
    public function getSesConfigInput(): ?SesConfigInput {
        $val = $this->getBackingStore()->get('sesConfigInput');
        if (is_null($val) || $val instanceof SesConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sesConfigInput'");
    }

    /**
     * Gets the SmtpConfigInput property value. Composed type representation for type SmtpConfigInput
     * @return SmtpConfigInput|null
    */
    public function getSmtpConfigInput(): ?SmtpConfigInput {
        $val = $this->getBackingStore()->get('smtpConfigInput');
        if (is_null($val) || $val instanceof SmtpConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'smtpConfigInput'");
    }

    /**
     * Gets the TelegramConfigInput property value. Composed type representation for type TelegramConfigInput
     * @return TelegramConfigInput|null
    */
    public function getTelegramConfigInput(): ?TelegramConfigInput {
        $val = $this->getBackingStore()->get('telegramConfigInput');
        if (is_null($val) || $val instanceof TelegramConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'telegramConfigInput'");
    }

    /**
     * Gets the TwilioConfigInput property value. Composed type representation for type TwilioConfigInput
     * @return TwilioConfigInput|null
    */
    public function getTwilioConfigInput(): ?TwilioConfigInput {
        $val = $this->getBackingStore()->get('twilioConfigInput');
        if (is_null($val) || $val instanceof TwilioConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'twilioConfigInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getInboxConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getInboxConfigInput());
        } else if ($this->getSesCompatibleConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getSesCompatibleConfigInput());
        } else if ($this->getSesConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getSesConfigInput());
        } else if ($this->getSmtpConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getSmtpConfigInput());
        } else if ($this->getTelegramConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getTelegramConfigInput());
        } else if ($this->getTwilioConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getTwilioConfigInput());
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
     * Sets the InboxConfigInput property value. Composed type representation for type InboxConfigInput
     * @param InboxConfigInput|null $value Value to set for the InboxConfigInput property.
    */
    public function setInboxConfigInput(?InboxConfigInput $value): void {
        $this->getBackingStore()->set('inboxConfigInput', $value);
    }

    /**
     * Sets the SesCompatibleConfigInput property value. Composed type representation for type SesCompatibleConfigInput
     * @param SesCompatibleConfigInput|null $value Value to set for the SesCompatibleConfigInput property.
    */
    public function setSesCompatibleConfigInput(?SesCompatibleConfigInput $value): void {
        $this->getBackingStore()->set('sesCompatibleConfigInput', $value);
    }

    /**
     * Sets the SesConfigInput property value. Composed type representation for type SesConfigInput
     * @param SesConfigInput|null $value Value to set for the SesConfigInput property.
    */
    public function setSesConfigInput(?SesConfigInput $value): void {
        $this->getBackingStore()->set('sesConfigInput', $value);
    }

    /**
     * Sets the SmtpConfigInput property value. Composed type representation for type SmtpConfigInput
     * @param SmtpConfigInput|null $value Value to set for the SmtpConfigInput property.
    */
    public function setSmtpConfigInput(?SmtpConfigInput $value): void {
        $this->getBackingStore()->set('smtpConfigInput', $value);
    }

    /**
     * Sets the TelegramConfigInput property value. Composed type representation for type TelegramConfigInput
     * @param TelegramConfigInput|null $value Value to set for the TelegramConfigInput property.
    */
    public function setTelegramConfigInput(?TelegramConfigInput $value): void {
        $this->getBackingStore()->set('telegramConfigInput', $value);
    }

    /**
     * Sets the TwilioConfigInput property value. Composed type representation for type TwilioConfigInput
     * @param TwilioConfigInput|null $value Value to set for the TwilioConfigInput property.
    */
    public function setTwilioConfigInput(?TwilioConfigInput $value): void {
        $this->getBackingStore()->set('twilioConfigInput', $value);
    }

}
