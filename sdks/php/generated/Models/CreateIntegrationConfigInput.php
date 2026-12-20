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
 * Composed type wrapper for classes ConnectedSesConfigInput, ConnectedSmsConfigInput, ConnectedSmtpConfigInput, ConnectedTelegramConfigInput, GenericConfigInput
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
            if ('connectedSes' === $mappingValue) {
                $result->setConnectedSesConfigInput(new ConnectedSesConfigInput());
            } else if ('connectedSms' === $mappingValue) {
                $result->setConnectedSmsConfigInput(new ConnectedSmsConfigInput());
            } else if ('connectedSmtp' === $mappingValue) {
                $result->setConnectedSmtpConfigInput(new ConnectedSmtpConfigInput());
            } else if ('connectedTelegram' === $mappingValue) {
                $result->setConnectedTelegramConfigInput(new ConnectedTelegramConfigInput());
            } else if ('generic' === $mappingValue) {
                $result->setGenericConfigInput(new GenericConfigInput());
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
     * Gets the ConnectedSesConfigInput property value. Composed type representation for type ConnectedSesConfigInput
     * @return ConnectedSesConfigInput|null
    */
    public function getConnectedSesConfigInput(): ?ConnectedSesConfigInput {
        $val = $this->getBackingStore()->get('connectedSesConfigInput');
        if (is_null($val) || $val instanceof ConnectedSesConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectedSesConfigInput'");
    }

    /**
     * Gets the ConnectedSmsConfigInput property value. Composed type representation for type ConnectedSmsConfigInput
     * @return ConnectedSmsConfigInput|null
    */
    public function getConnectedSmsConfigInput(): ?ConnectedSmsConfigInput {
        $val = $this->getBackingStore()->get('connectedSmsConfigInput');
        if (is_null($val) || $val instanceof ConnectedSmsConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectedSmsConfigInput'");
    }

    /**
     * Gets the ConnectedSmtpConfigInput property value. Composed type representation for type ConnectedSmtpConfigInput
     * @return ConnectedSmtpConfigInput|null
    */
    public function getConnectedSmtpConfigInput(): ?ConnectedSmtpConfigInput {
        $val = $this->getBackingStore()->get('connectedSmtpConfigInput');
        if (is_null($val) || $val instanceof ConnectedSmtpConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectedSmtpConfigInput'");
    }

    /**
     * Gets the ConnectedTelegramConfigInput property value. Composed type representation for type ConnectedTelegramConfigInput
     * @return ConnectedTelegramConfigInput|null
    */
    public function getConnectedTelegramConfigInput(): ?ConnectedTelegramConfigInput {
        $val = $this->getBackingStore()->get('connectedTelegramConfigInput');
        if (is_null($val) || $val instanceof ConnectedTelegramConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectedTelegramConfigInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getConnectedSesConfigInput() !== null) {
            return $this->getConnectedSesConfigInput()->getFieldDeserializers();
        } else if ($this->getConnectedSmsConfigInput() !== null) {
            return $this->getConnectedSmsConfigInput()->getFieldDeserializers();
        } else if ($this->getConnectedSmtpConfigInput() !== null) {
            return $this->getConnectedSmtpConfigInput()->getFieldDeserializers();
        } else if ($this->getConnectedTelegramConfigInput() !== null) {
            return $this->getConnectedTelegramConfigInput()->getFieldDeserializers();
        } else if ($this->getGenericConfigInput() !== null) {
            return $this->getGenericConfigInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the GenericConfigInput property value. Composed type representation for type GenericConfigInput
     * @return GenericConfigInput|null
    */
    public function getGenericConfigInput(): ?GenericConfigInput {
        $val = $this->getBackingStore()->get('genericConfigInput');
        if (is_null($val) || $val instanceof GenericConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'genericConfigInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getConnectedSesConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getConnectedSesConfigInput());
        } else if ($this->getConnectedSmsConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getConnectedSmsConfigInput());
        } else if ($this->getConnectedSmtpConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getConnectedSmtpConfigInput());
        } else if ($this->getConnectedTelegramConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getConnectedTelegramConfigInput());
        } else if ($this->getGenericConfigInput() !== null) {
            $writer->writeObjectValue(null, $this->getGenericConfigInput());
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
     * Sets the ConnectedSesConfigInput property value. Composed type representation for type ConnectedSesConfigInput
     * @param ConnectedSesConfigInput|null $value Value to set for the ConnectedSesConfigInput property.
    */
    public function setConnectedSesConfigInput(?ConnectedSesConfigInput $value): void {
        $this->getBackingStore()->set('connectedSesConfigInput', $value);
    }

    /**
     * Sets the ConnectedSmsConfigInput property value. Composed type representation for type ConnectedSmsConfigInput
     * @param ConnectedSmsConfigInput|null $value Value to set for the ConnectedSmsConfigInput property.
    */
    public function setConnectedSmsConfigInput(?ConnectedSmsConfigInput $value): void {
        $this->getBackingStore()->set('connectedSmsConfigInput', $value);
    }

    /**
     * Sets the ConnectedSmtpConfigInput property value. Composed type representation for type ConnectedSmtpConfigInput
     * @param ConnectedSmtpConfigInput|null $value Value to set for the ConnectedSmtpConfigInput property.
    */
    public function setConnectedSmtpConfigInput(?ConnectedSmtpConfigInput $value): void {
        $this->getBackingStore()->set('connectedSmtpConfigInput', $value);
    }

    /**
     * Sets the ConnectedTelegramConfigInput property value. Composed type representation for type ConnectedTelegramConfigInput
     * @param ConnectedTelegramConfigInput|null $value Value to set for the ConnectedTelegramConfigInput property.
    */
    public function setConnectedTelegramConfigInput(?ConnectedTelegramConfigInput $value): void {
        $this->getBackingStore()->set('connectedTelegramConfigInput', $value);
    }

    /**
     * Sets the GenericConfigInput property value. Composed type representation for type GenericConfigInput
     * @param GenericConfigInput|null $value Value to set for the GenericConfigInput property.
    */
    public function setGenericConfigInput(?GenericConfigInput $value): void {
        $this->getBackingStore()->set('genericConfigInput', $value);
    }

}
