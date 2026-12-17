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
 * Composed type wrapper for classes ConnectedSesConfig, ConnectedSmsConfig, ConnectedSmtpConfig, ConnectedTelegramConfig, InboxConfig, SesCompatibleConfig, SesConfig, SmtpConfig, TelegramConfig, TwilioApiKeyConfig, TwilioAuthTokenConfig
*/
class IntegrationConfig implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new IntegrationConfig and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return IntegrationConfig
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): IntegrationConfig {
        $result = new IntegrationConfig();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('connectedSes' === $mappingValue) {
                $result->setConnectedSesConfig(new ConnectedSesConfig());
            } else if ('connectedSms' === $mappingValue) {
                $result->setConnectedSmsConfig(new ConnectedSmsConfig());
            } else if ('connectedSmtp' === $mappingValue) {
                $result->setConnectedSmtpConfig(new ConnectedSmtpConfig());
            } else if ('connectedTelegram' === $mappingValue) {
                $result->setConnectedTelegramConfig(new ConnectedTelegramConfig());
            } else if ('inbox' === $mappingValue) {
                $result->setInboxConfig(new InboxConfig());
            } else if ('sesCompatible' === $mappingValue) {
                $result->setSesCompatibleConfig(new SesCompatibleConfig());
            } else if ('ses' === $mappingValue) {
                $result->setSesConfig(new SesConfig());
            } else if ('smtp' === $mappingValue) {
                $result->setSmtpConfig(new SmtpConfig());
            } else if ('telegram' === $mappingValue) {
                $result->setTelegramConfig(new TelegramConfig());
            } else if ('twilioApiKey' === $mappingValue) {
                $result->setTwilioApiKeyConfig(new TwilioApiKeyConfig());
            } else if ('twilioAuthToken' === $mappingValue) {
                $result->setTwilioAuthTokenConfig(new TwilioAuthTokenConfig());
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
     * Gets the ConnectedSesConfig property value. Composed type representation for type ConnectedSesConfig
     * @return ConnectedSesConfig|null
    */
    public function getConnectedSesConfig(): ?ConnectedSesConfig {
        $val = $this->getBackingStore()->get('connectedSesConfig');
        if (is_null($val) || $val instanceof ConnectedSesConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectedSesConfig'");
    }

    /**
     * Gets the ConnectedSmsConfig property value. Composed type representation for type ConnectedSmsConfig
     * @return ConnectedSmsConfig|null
    */
    public function getConnectedSmsConfig(): ?ConnectedSmsConfig {
        $val = $this->getBackingStore()->get('connectedSmsConfig');
        if (is_null($val) || $val instanceof ConnectedSmsConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectedSmsConfig'");
    }

    /**
     * Gets the ConnectedSmtpConfig property value. Composed type representation for type ConnectedSmtpConfig
     * @return ConnectedSmtpConfig|null
    */
    public function getConnectedSmtpConfig(): ?ConnectedSmtpConfig {
        $val = $this->getBackingStore()->get('connectedSmtpConfig');
        if (is_null($val) || $val instanceof ConnectedSmtpConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectedSmtpConfig'");
    }

    /**
     * Gets the ConnectedTelegramConfig property value. Composed type representation for type ConnectedTelegramConfig
     * @return ConnectedTelegramConfig|null
    */
    public function getConnectedTelegramConfig(): ?ConnectedTelegramConfig {
        $val = $this->getBackingStore()->get('connectedTelegramConfig');
        if (is_null($val) || $val instanceof ConnectedTelegramConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectedTelegramConfig'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getConnectedSesConfig() !== null) {
            return $this->getConnectedSesConfig()->getFieldDeserializers();
        } else if ($this->getConnectedSmsConfig() !== null) {
            return $this->getConnectedSmsConfig()->getFieldDeserializers();
        } else if ($this->getConnectedSmtpConfig() !== null) {
            return $this->getConnectedSmtpConfig()->getFieldDeserializers();
        } else if ($this->getConnectedTelegramConfig() !== null) {
            return $this->getConnectedTelegramConfig()->getFieldDeserializers();
        } else if ($this->getInboxConfig() !== null) {
            return $this->getInboxConfig()->getFieldDeserializers();
        } else if ($this->getSesCompatibleConfig() !== null) {
            return $this->getSesCompatibleConfig()->getFieldDeserializers();
        } else if ($this->getSesConfig() !== null) {
            return $this->getSesConfig()->getFieldDeserializers();
        } else if ($this->getSmtpConfig() !== null) {
            return $this->getSmtpConfig()->getFieldDeserializers();
        } else if ($this->getTelegramConfig() !== null) {
            return $this->getTelegramConfig()->getFieldDeserializers();
        } else if ($this->getTwilioApiKeyConfig() !== null) {
            return $this->getTwilioApiKeyConfig()->getFieldDeserializers();
        } else if ($this->getTwilioAuthTokenConfig() !== null) {
            return $this->getTwilioAuthTokenConfig()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the InboxConfig property value. Composed type representation for type InboxConfig
     * @return InboxConfig|null
    */
    public function getInboxConfig(): ?InboxConfig {
        $val = $this->getBackingStore()->get('inboxConfig');
        if (is_null($val) || $val instanceof InboxConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'inboxConfig'");
    }

    /**
     * Gets the SesCompatibleConfig property value. Composed type representation for type SesCompatibleConfig
     * @return SesCompatibleConfig|null
    */
    public function getSesCompatibleConfig(): ?SesCompatibleConfig {
        $val = $this->getBackingStore()->get('sesCompatibleConfig');
        if (is_null($val) || $val instanceof SesCompatibleConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sesCompatibleConfig'");
    }

    /**
     * Gets the SesConfig property value. Composed type representation for type SesConfig
     * @return SesConfig|null
    */
    public function getSesConfig(): ?SesConfig {
        $val = $this->getBackingStore()->get('sesConfig');
        if (is_null($val) || $val instanceof SesConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sesConfig'");
    }

    /**
     * Gets the SmtpConfig property value. Composed type representation for type SmtpConfig
     * @return SmtpConfig|null
    */
    public function getSmtpConfig(): ?SmtpConfig {
        $val = $this->getBackingStore()->get('smtpConfig');
        if (is_null($val) || $val instanceof SmtpConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'smtpConfig'");
    }

    /**
     * Gets the TelegramConfig property value. Composed type representation for type TelegramConfig
     * @return TelegramConfig|null
    */
    public function getTelegramConfig(): ?TelegramConfig {
        $val = $this->getBackingStore()->get('telegramConfig');
        if (is_null($val) || $val instanceof TelegramConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'telegramConfig'");
    }

    /**
     * Gets the TwilioApiKeyConfig property value. Composed type representation for type TwilioApiKeyConfig
     * @return TwilioApiKeyConfig|null
    */
    public function getTwilioApiKeyConfig(): ?TwilioApiKeyConfig {
        $val = $this->getBackingStore()->get('twilioApiKeyConfig');
        if (is_null($val) || $val instanceof TwilioApiKeyConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'twilioApiKeyConfig'");
    }

    /**
     * Gets the TwilioAuthTokenConfig property value. Composed type representation for type TwilioAuthTokenConfig
     * @return TwilioAuthTokenConfig|null
    */
    public function getTwilioAuthTokenConfig(): ?TwilioAuthTokenConfig {
        $val = $this->getBackingStore()->get('twilioAuthTokenConfig');
        if (is_null($val) || $val instanceof TwilioAuthTokenConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'twilioAuthTokenConfig'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getConnectedSesConfig() !== null) {
            $writer->writeObjectValue(null, $this->getConnectedSesConfig());
        } else if ($this->getConnectedSmsConfig() !== null) {
            $writer->writeObjectValue(null, $this->getConnectedSmsConfig());
        } else if ($this->getConnectedSmtpConfig() !== null) {
            $writer->writeObjectValue(null, $this->getConnectedSmtpConfig());
        } else if ($this->getConnectedTelegramConfig() !== null) {
            $writer->writeObjectValue(null, $this->getConnectedTelegramConfig());
        } else if ($this->getInboxConfig() !== null) {
            $writer->writeObjectValue(null, $this->getInboxConfig());
        } else if ($this->getSesCompatibleConfig() !== null) {
            $writer->writeObjectValue(null, $this->getSesCompatibleConfig());
        } else if ($this->getSesConfig() !== null) {
            $writer->writeObjectValue(null, $this->getSesConfig());
        } else if ($this->getSmtpConfig() !== null) {
            $writer->writeObjectValue(null, $this->getSmtpConfig());
        } else if ($this->getTelegramConfig() !== null) {
            $writer->writeObjectValue(null, $this->getTelegramConfig());
        } else if ($this->getTwilioApiKeyConfig() !== null) {
            $writer->writeObjectValue(null, $this->getTwilioApiKeyConfig());
        } else if ($this->getTwilioAuthTokenConfig() !== null) {
            $writer->writeObjectValue(null, $this->getTwilioAuthTokenConfig());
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
     * Sets the ConnectedSesConfig property value. Composed type representation for type ConnectedSesConfig
     * @param ConnectedSesConfig|null $value Value to set for the ConnectedSesConfig property.
    */
    public function setConnectedSesConfig(?ConnectedSesConfig $value): void {
        $this->getBackingStore()->set('connectedSesConfig', $value);
    }

    /**
     * Sets the ConnectedSmsConfig property value. Composed type representation for type ConnectedSmsConfig
     * @param ConnectedSmsConfig|null $value Value to set for the ConnectedSmsConfig property.
    */
    public function setConnectedSmsConfig(?ConnectedSmsConfig $value): void {
        $this->getBackingStore()->set('connectedSmsConfig', $value);
    }

    /**
     * Sets the ConnectedSmtpConfig property value. Composed type representation for type ConnectedSmtpConfig
     * @param ConnectedSmtpConfig|null $value Value to set for the ConnectedSmtpConfig property.
    */
    public function setConnectedSmtpConfig(?ConnectedSmtpConfig $value): void {
        $this->getBackingStore()->set('connectedSmtpConfig', $value);
    }

    /**
     * Sets the ConnectedTelegramConfig property value. Composed type representation for type ConnectedTelegramConfig
     * @param ConnectedTelegramConfig|null $value Value to set for the ConnectedTelegramConfig property.
    */
    public function setConnectedTelegramConfig(?ConnectedTelegramConfig $value): void {
        $this->getBackingStore()->set('connectedTelegramConfig', $value);
    }

    /**
     * Sets the InboxConfig property value. Composed type representation for type InboxConfig
     * @param InboxConfig|null $value Value to set for the InboxConfig property.
    */
    public function setInboxConfig(?InboxConfig $value): void {
        $this->getBackingStore()->set('inboxConfig', $value);
    }

    /**
     * Sets the SesCompatibleConfig property value. Composed type representation for type SesCompatibleConfig
     * @param SesCompatibleConfig|null $value Value to set for the SesCompatibleConfig property.
    */
    public function setSesCompatibleConfig(?SesCompatibleConfig $value): void {
        $this->getBackingStore()->set('sesCompatibleConfig', $value);
    }

    /**
     * Sets the SesConfig property value. Composed type representation for type SesConfig
     * @param SesConfig|null $value Value to set for the SesConfig property.
    */
    public function setSesConfig(?SesConfig $value): void {
        $this->getBackingStore()->set('sesConfig', $value);
    }

    /**
     * Sets the SmtpConfig property value. Composed type representation for type SmtpConfig
     * @param SmtpConfig|null $value Value to set for the SmtpConfig property.
    */
    public function setSmtpConfig(?SmtpConfig $value): void {
        $this->getBackingStore()->set('smtpConfig', $value);
    }

    /**
     * Sets the TelegramConfig property value. Composed type representation for type TelegramConfig
     * @param TelegramConfig|null $value Value to set for the TelegramConfig property.
    */
    public function setTelegramConfig(?TelegramConfig $value): void {
        $this->getBackingStore()->set('telegramConfig', $value);
    }

    /**
     * Sets the TwilioApiKeyConfig property value. Composed type representation for type TwilioApiKeyConfig
     * @param TwilioApiKeyConfig|null $value Value to set for the TwilioApiKeyConfig property.
    */
    public function setTwilioApiKeyConfig(?TwilioApiKeyConfig $value): void {
        $this->getBackingStore()->set('twilioApiKeyConfig', $value);
    }

    /**
     * Sets the TwilioAuthTokenConfig property value. Composed type representation for type TwilioAuthTokenConfig
     * @param TwilioAuthTokenConfig|null $value Value to set for the TwilioAuthTokenConfig property.
    */
    public function setTwilioAuthTokenConfig(?TwilioAuthTokenConfig $value): void {
        $this->getBackingStore()->set('twilioAuthTokenConfig', $value);
    }

}
