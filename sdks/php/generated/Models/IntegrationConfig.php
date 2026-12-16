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
 * Composed type wrapper for classes InboxConfig, SesCompatibleConfig, SesConfig, SmsHttpConfig, SmtpConfig, TelegramConfig, TwilioApiKeyConfig, TwilioAuthTokenConfig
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
            if ('inbox' === $mappingValue) {
                $result->setInboxConfig(new InboxConfig());
            } else if ('sesCompatible' === $mappingValue) {
                $result->setSesCompatibleConfig(new SesCompatibleConfig());
            } else if ('ses' === $mappingValue) {
                $result->setSesConfig(new SesConfig());
            } else if ('smsHttp' === $mappingValue) {
                $result->setSmsHttpConfig(new SmsHttpConfig());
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getInboxConfig() !== null) {
            return $this->getInboxConfig()->getFieldDeserializers();
        } else if ($this->getSesCompatibleConfig() !== null) {
            return $this->getSesCompatibleConfig()->getFieldDeserializers();
        } else if ($this->getSesConfig() !== null) {
            return $this->getSesConfig()->getFieldDeserializers();
        } else if ($this->getSmsHttpConfig() !== null) {
            return $this->getSmsHttpConfig()->getFieldDeserializers();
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
     * Gets the SmsHttpConfig property value. Composed type representation for type SmsHttpConfig
     * @return SmsHttpConfig|null
    */
    public function getSmsHttpConfig(): ?SmsHttpConfig {
        $val = $this->getBackingStore()->get('smsHttpConfig');
        if (is_null($val) || $val instanceof SmsHttpConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'smsHttpConfig'");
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
        if ($this->getInboxConfig() !== null) {
            $writer->writeObjectValue(null, $this->getInboxConfig());
        } else if ($this->getSesCompatibleConfig() !== null) {
            $writer->writeObjectValue(null, $this->getSesCompatibleConfig());
        } else if ($this->getSesConfig() !== null) {
            $writer->writeObjectValue(null, $this->getSesConfig());
        } else if ($this->getSmsHttpConfig() !== null) {
            $writer->writeObjectValue(null, $this->getSmsHttpConfig());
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
     * Sets the SmsHttpConfig property value. Composed type representation for type SmsHttpConfig
     * @param SmsHttpConfig|null $value Value to set for the SmsHttpConfig property.
    */
    public function setSmsHttpConfig(?SmsHttpConfig $value): void {
        $this->getBackingStore()->set('smsHttpConfig', $value);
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
