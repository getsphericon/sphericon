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
 * Composed type wrapper for classes InboxConfigInput, SesCompatibleConfigInput, SesConfigInput, SmsHttpConfigInput, SmtpConfigInput, TelegramConfigInput, TwilioApiKeyConfigInput, TwilioAuthTokenConfigInput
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
            } else if ('smsHttp' === $mappingValue) {
                $result->setSmsHttpConfigInput(new SmsHttpConfigInput());
            } else if ('smtp' === $mappingValue) {
                $result->setSmtpConfigInput(new SmtpConfigInput());
            } else if ('telegram' === $mappingValue) {
                $result->setTelegramConfigInput(new TelegramConfigInput());
            } else if ('twilioApiKey' === $mappingValue) {
                $result->setTwilioApiKeyConfigInput(new TwilioApiKeyConfigInput());
            } else if ('twilioAuthToken' === $mappingValue) {
                $result->setTwilioAuthTokenConfigInput(new TwilioAuthTokenConfigInput());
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
        } else if ($this->getSmsHttpConfigInput() !== null) {
            return $this->getSmsHttpConfigInput()->getFieldDeserializers();
        } else if ($this->getSmtpConfigInput() !== null) {
            return $this->getSmtpConfigInput()->getFieldDeserializers();
        } else if ($this->getTelegramConfigInput() !== null) {
            return $this->getTelegramConfigInput()->getFieldDeserializers();
        } else if ($this->getTwilioApiKeyConfigInput() !== null) {
            return $this->getTwilioApiKeyConfigInput()->getFieldDeserializers();
        } else if ($this->getTwilioAuthTokenConfigInput() !== null) {
            return $this->getTwilioAuthTokenConfigInput()->getFieldDeserializers();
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
     * Gets the SmsHttpConfigInput property value. Composed type representation for type SmsHttpConfigInput
     * @return SmsHttpConfigInput|null
    */
    public function getSmsHttpConfigInput(): ?SmsHttpConfigInput {
        $val = $this->getBackingStore()->get('smsHttpConfigInput');
        if (is_null($val) || $val instanceof SmsHttpConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'smsHttpConfigInput'");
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
     * Gets the TwilioApiKeyConfigInput property value. Composed type representation for type TwilioApiKeyConfigInput
     * @return TwilioApiKeyConfigInput|null
    */
    public function getTwilioApiKeyConfigInput(): ?TwilioApiKeyConfigInput {
        $val = $this->getBackingStore()->get('twilioApiKeyConfigInput');
        if (is_null($val) || $val instanceof TwilioApiKeyConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'twilioApiKeyConfigInput'");
    }

    /**
     * Gets the TwilioAuthTokenConfigInput property value. Composed type representation for type TwilioAuthTokenConfigInput
     * @return TwilioAuthTokenConfigInput|null
    */
    public function getTwilioAuthTokenConfigInput(): ?TwilioAuthTokenConfigInput {
        $val = $this->getBackingStore()->get('twilioAuthTokenConfigInput');
        if (is_null($val) || $val instanceof TwilioAuthTokenConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'twilioAuthTokenConfigInput'");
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
        } else if ($this->getSmsHttpConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getSmsHttpConfigInput());
        } else if ($this->getSmtpConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getSmtpConfigInput());
        } else if ($this->getTelegramConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getTelegramConfigInput());
        } else if ($this->getTwilioApiKeyConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getTwilioApiKeyConfigInput());
        } else if ($this->getTwilioAuthTokenConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getTwilioAuthTokenConfigInput());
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
     * Sets the SmsHttpConfigInput property value. Composed type representation for type SmsHttpConfigInput
     * @param SmsHttpConfigInput|null $value Value to set for the SmsHttpConfigInput property.
    */
    public function setSmsHttpConfigInput(?SmsHttpConfigInput $value): void {
        $this->getBackingStore()->set('smsHttpConfigInput', $value);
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
     * Sets the TwilioApiKeyConfigInput property value. Composed type representation for type TwilioApiKeyConfigInput
     * @param TwilioApiKeyConfigInput|null $value Value to set for the TwilioApiKeyConfigInput property.
    */
    public function setTwilioApiKeyConfigInput(?TwilioApiKeyConfigInput $value): void {
        $this->getBackingStore()->set('twilioApiKeyConfigInput', $value);
    }

    /**
     * Sets the TwilioAuthTokenConfigInput property value. Composed type representation for type TwilioAuthTokenConfigInput
     * @param TwilioAuthTokenConfigInput|null $value Value to set for the TwilioAuthTokenConfigInput property.
    */
    public function setTwilioAuthTokenConfigInput(?TwilioAuthTokenConfigInput $value): void {
        $this->getBackingStore()->set('twilioAuthTokenConfigInput', $value);
    }

}
