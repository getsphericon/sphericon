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
 * Composed type wrapper for classes CreateSesCompatibleConfigInput, CreateSesConfigInput, CreateSmsHttpConfigInput, CreateTelegramConfigInput, CreateTwilioApiKeyConfigInput, CreateTwilioAuthTokenConfigInput, InboxConfigInput, SmtpConfigInput
*/
class CreateIntegrationConfigInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateIntegrationConfigInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateIntegrationConfigInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateIntegrationConfigInput {
        $result = new CreateIntegrationConfigInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('sesCompatible' === $mappingValue) {
                $result->setCreateSesCompatibleConfigInput(new CreateSesCompatibleConfigInput());
            } else if ('ses' === $mappingValue) {
                $result->setCreateSesConfigInput(new CreateSesConfigInput());
            } else if ('smsHttp' === $mappingValue) {
                $result->setCreateSmsHttpConfigInput(new CreateSmsHttpConfigInput());
            } else if ('telegram' === $mappingValue) {
                $result->setCreateTelegramConfigInput(new CreateTelegramConfigInput());
            } else if ('twilioApiKey' === $mappingValue) {
                $result->setCreateTwilioApiKeyConfigInput(new CreateTwilioApiKeyConfigInput());
            } else if ('twilioAuthToken' === $mappingValue) {
                $result->setCreateTwilioAuthTokenConfigInput(new CreateTwilioAuthTokenConfigInput());
            } else if ('inbox' === $mappingValue) {
                $result->setInboxConfigInput(new InboxConfigInput());
            } else if ('smtp' === $mappingValue) {
                $result->setSmtpConfigInput(new SmtpConfigInput());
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
     * Gets the CreateSesCompatibleConfigInput property value. Composed type representation for type CreateSesCompatibleConfigInput
     * @return CreateSesCompatibleConfigInput|null
    */
    public function getCreateSesCompatibleConfigInput(): ?CreateSesCompatibleConfigInput {
        $val = $this->getBackingStore()->get('createSesCompatibleConfigInput');
        if (is_null($val) || $val instanceof CreateSesCompatibleConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createSesCompatibleConfigInput'");
    }

    /**
     * Gets the CreateSesConfigInput property value. Composed type representation for type CreateSesConfigInput
     * @return CreateSesConfigInput|null
    */
    public function getCreateSesConfigInput(): ?CreateSesConfigInput {
        $val = $this->getBackingStore()->get('createSesConfigInput');
        if (is_null($val) || $val instanceof CreateSesConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createSesConfigInput'");
    }

    /**
     * Gets the CreateSmsHttpConfigInput property value. Composed type representation for type CreateSmsHttpConfigInput
     * @return CreateSmsHttpConfigInput|null
    */
    public function getCreateSmsHttpConfigInput(): ?CreateSmsHttpConfigInput {
        $val = $this->getBackingStore()->get('createSmsHttpConfigInput');
        if (is_null($val) || $val instanceof CreateSmsHttpConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createSmsHttpConfigInput'");
    }

    /**
     * Gets the CreateTelegramConfigInput property value. Composed type representation for type CreateTelegramConfigInput
     * @return CreateTelegramConfigInput|null
    */
    public function getCreateTelegramConfigInput(): ?CreateTelegramConfigInput {
        $val = $this->getBackingStore()->get('createTelegramConfigInput');
        if (is_null($val) || $val instanceof CreateTelegramConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createTelegramConfigInput'");
    }

    /**
     * Gets the CreateTwilioApiKeyConfigInput property value. Composed type representation for type CreateTwilioApiKeyConfigInput
     * @return CreateTwilioApiKeyConfigInput|null
    */
    public function getCreateTwilioApiKeyConfigInput(): ?CreateTwilioApiKeyConfigInput {
        $val = $this->getBackingStore()->get('createTwilioApiKeyConfigInput');
        if (is_null($val) || $val instanceof CreateTwilioApiKeyConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createTwilioApiKeyConfigInput'");
    }

    /**
     * Gets the CreateTwilioAuthTokenConfigInput property value. Composed type representation for type CreateTwilioAuthTokenConfigInput
     * @return CreateTwilioAuthTokenConfigInput|null
    */
    public function getCreateTwilioAuthTokenConfigInput(): ?CreateTwilioAuthTokenConfigInput {
        $val = $this->getBackingStore()->get('createTwilioAuthTokenConfigInput');
        if (is_null($val) || $val instanceof CreateTwilioAuthTokenConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createTwilioAuthTokenConfigInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getCreateSesCompatibleConfigInput() !== null) {
            return $this->getCreateSesCompatibleConfigInput()->getFieldDeserializers();
        } else if ($this->getCreateSesConfigInput() !== null) {
            return $this->getCreateSesConfigInput()->getFieldDeserializers();
        } else if ($this->getCreateSmsHttpConfigInput() !== null) {
            return $this->getCreateSmsHttpConfigInput()->getFieldDeserializers();
        } else if ($this->getCreateTelegramConfigInput() !== null) {
            return $this->getCreateTelegramConfigInput()->getFieldDeserializers();
        } else if ($this->getCreateTwilioApiKeyConfigInput() !== null) {
            return $this->getCreateTwilioApiKeyConfigInput()->getFieldDeserializers();
        } else if ($this->getCreateTwilioAuthTokenConfigInput() !== null) {
            return $this->getCreateTwilioAuthTokenConfigInput()->getFieldDeserializers();
        } else if ($this->getInboxConfigInput() !== null) {
            return $this->getInboxConfigInput()->getFieldDeserializers();
        } else if ($this->getSmtpConfigInput() !== null) {
            return $this->getSmtpConfigInput()->getFieldDeserializers();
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getCreateSesCompatibleConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getCreateSesCompatibleConfigInput());
        } else if ($this->getCreateSesConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getCreateSesConfigInput());
        } else if ($this->getCreateSmsHttpConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getCreateSmsHttpConfigInput());
        } else if ($this->getCreateTelegramConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getCreateTelegramConfigInput());
        } else if ($this->getCreateTwilioApiKeyConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getCreateTwilioApiKeyConfigInput());
        } else if ($this->getCreateTwilioAuthTokenConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getCreateTwilioAuthTokenConfigInput());
        } else if ($this->getInboxConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getInboxConfigInput());
        } else if ($this->getSmtpConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getSmtpConfigInput());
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
     * Sets the CreateSesCompatibleConfigInput property value. Composed type representation for type CreateSesCompatibleConfigInput
     * @param CreateSesCompatibleConfigInput|null $value Value to set for the CreateSesCompatibleConfigInput property.
    */
    public function setCreateSesCompatibleConfigInput(?CreateSesCompatibleConfigInput $value): void {
        $this->getBackingStore()->set('createSesCompatibleConfigInput', $value);
    }

    /**
     * Sets the CreateSesConfigInput property value. Composed type representation for type CreateSesConfigInput
     * @param CreateSesConfigInput|null $value Value to set for the CreateSesConfigInput property.
    */
    public function setCreateSesConfigInput(?CreateSesConfigInput $value): void {
        $this->getBackingStore()->set('createSesConfigInput', $value);
    }

    /**
     * Sets the CreateSmsHttpConfigInput property value. Composed type representation for type CreateSmsHttpConfigInput
     * @param CreateSmsHttpConfigInput|null $value Value to set for the CreateSmsHttpConfigInput property.
    */
    public function setCreateSmsHttpConfigInput(?CreateSmsHttpConfigInput $value): void {
        $this->getBackingStore()->set('createSmsHttpConfigInput', $value);
    }

    /**
     * Sets the CreateTelegramConfigInput property value. Composed type representation for type CreateTelegramConfigInput
     * @param CreateTelegramConfigInput|null $value Value to set for the CreateTelegramConfigInput property.
    */
    public function setCreateTelegramConfigInput(?CreateTelegramConfigInput $value): void {
        $this->getBackingStore()->set('createTelegramConfigInput', $value);
    }

    /**
     * Sets the CreateTwilioApiKeyConfigInput property value. Composed type representation for type CreateTwilioApiKeyConfigInput
     * @param CreateTwilioApiKeyConfigInput|null $value Value to set for the CreateTwilioApiKeyConfigInput property.
    */
    public function setCreateTwilioApiKeyConfigInput(?CreateTwilioApiKeyConfigInput $value): void {
        $this->getBackingStore()->set('createTwilioApiKeyConfigInput', $value);
    }

    /**
     * Sets the CreateTwilioAuthTokenConfigInput property value. Composed type representation for type CreateTwilioAuthTokenConfigInput
     * @param CreateTwilioAuthTokenConfigInput|null $value Value to set for the CreateTwilioAuthTokenConfigInput property.
    */
    public function setCreateTwilioAuthTokenConfigInput(?CreateTwilioAuthTokenConfigInput $value): void {
        $this->getBackingStore()->set('createTwilioAuthTokenConfigInput', $value);
    }

    /**
     * Sets the InboxConfigInput property value. Composed type representation for type InboxConfigInput
     * @param InboxConfigInput|null $value Value to set for the InboxConfigInput property.
    */
    public function setInboxConfigInput(?InboxConfigInput $value): void {
        $this->getBackingStore()->set('inboxConfigInput', $value);
    }

    /**
     * Sets the SmtpConfigInput property value. Composed type representation for type SmtpConfigInput
     * @param SmtpConfigInput|null $value Value to set for the SmtpConfigInput property.
    */
    public function setSmtpConfigInput(?SmtpConfigInput $value): void {
        $this->getBackingStore()->set('smtpConfigInput', $value);
    }

}
