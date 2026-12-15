<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Create an Integration. The provider and channel are derived from `config.kind`. A Test inbox (`inbox`) takes no credentials, never becomes the default by itself, and a second one is refused with 409. A Telegram bot (`telegram`) is checked with Telegram and its webhook set before the save; a refusal is a 400. A Twilio account (`twilioApiKey` or `twilioAuthToken`) is checked with Twilio and its sender's callbacks set before the save; a refusal is a 400
*/
class CreateIntegrationInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateIntegrationInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateIntegrationInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateIntegrationInput {
        return new CreateIntegrationInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the config property value. Provider config as a create writes it, discriminated by `kind`: what an update takes, with the secrets a create has no stored one of required (ADR 0234)
     * @return CreateIntegrationConfigInput|null
    */
    public function getConfig(): ?CreateIntegrationConfigInput {
        $val = $this->getBackingStore()->get('config');
        if (is_null($val) || $val instanceof CreateIntegrationConfigInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'config'");
    }

    /**
     * Gets the enabled property value. The enabled property
     * @return bool|null
    */
    public function getEnabled(): ?bool {
        $val = $this->getBackingStore()->get('enabled');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enabled'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'config' => fn(ParseNode $n) => $o->setConfig($n->getObjectValue([CreateIntegrationConfigInput::class, 'createFromDiscriminatorValue'])),
            'enabled' => fn(ParseNode $n) => $o->setEnabled($n->getBooleanValue()),
            'inbound' => fn(ParseNode $n) => $o->setInbound($n->getObjectValue([CreateInboundInput::class, 'createFromDiscriminatorValue'])),
            'isDefault' => fn(ParseNode $n) => $o->setIsDefault($n->getBooleanValue()),
            'maxPerDay' => fn(ParseNode $n) => $o->setMaxPerDay($n->getObjectValue([MaxPerDay::class, 'createFromDiscriminatorValue'])),
            'maxPerSecond' => fn(ParseNode $n) => $o->setMaxPerSecond($n->getObjectValue([MaxPerSecond::class, 'createFromDiscriminatorValue'])),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
        ];
    }

    /**
     * Gets the inbound property value. The Inbound adapter to read provider callbacks with, and its settings.
     * @return CreateInboundInput|null
    */
    public function getInbound(): ?CreateInboundInput {
        $val = $this->getBackingStore()->get('inbound');
        if (is_null($val) || $val instanceof CreateInboundInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'inbound'");
    }

    /**
     * Gets the isDefault property value. Whether it becomes its Channel's default. The first Integration of a Channel is its default whatever this says, except a Test inbox
     * @return bool|null
    */
    public function getIsDefault(): ?bool {
        $val = $this->getBackingStore()->get('isDefault');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'isDefault'");
    }

    /**
     * Gets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
     * @return MaxPerDay|null
    */
    public function getMaxPerDay(): ?MaxPerDay {
        $val = $this->getBackingStore()->get('maxPerDay');
        if (is_null($val) || $val instanceof MaxPerDay) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'maxPerDay'");
    }

    /**
     * Gets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
     * @return MaxPerSecond|null
    */
    public function getMaxPerSecond(): ?MaxPerSecond {
        $val = $this->getBackingStore()->get('maxPerSecond');
        if (is_null($val) || $val instanceof MaxPerSecond) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'maxPerSecond'");
    }

    /**
     * Gets the name property value. Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('config', $this->getConfig());
        $writer->writeBooleanValue('enabled', $this->getEnabled());
        $writer->writeObjectValue('inbound', $this->getInbound());
        $writer->writeBooleanValue('isDefault', $this->getIsDefault());
        $writer->writeObjectValue('maxPerDay', $this->getMaxPerDay());
        $writer->writeObjectValue('maxPerSecond', $this->getMaxPerSecond());
        $writer->writeStringValue('name', $this->getName());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the config property value. Provider config as a create writes it, discriminated by `kind`: what an update takes, with the secrets a create has no stored one of required (ADR 0234)
     * @param CreateIntegrationConfigInput|null $value Value to set for the config property.
    */
    public function setConfig(?CreateIntegrationConfigInput $value): void {
        $this->getBackingStore()->set('config', $value);
    }

    /**
     * Sets the enabled property value. The enabled property
     * @param bool|null $value Value to set for the enabled property.
    */
    public function setEnabled(?bool $value): void {
        $this->getBackingStore()->set('enabled', $value);
    }

    /**
     * Sets the inbound property value. The Inbound adapter to read provider callbacks with, and its settings.
     * @param CreateInboundInput|null $value Value to set for the inbound property.
    */
    public function setInbound(?CreateInboundInput $value): void {
        $this->getBackingStore()->set('inbound', $value);
    }

    /**
     * Sets the isDefault property value. Whether it becomes its Channel's default. The first Integration of a Channel is its default whatever this says, except a Test inbox
     * @param bool|null $value Value to set for the isDefault property.
    */
    public function setIsDefault(?bool $value): void {
        $this->getBackingStore()->set('isDefault', $value);
    }

    /**
     * Sets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
     * @param MaxPerDay|null $value Value to set for the maxPerDay property.
    */
    public function setMaxPerDay(?MaxPerDay $value): void {
        $this->getBackingStore()->set('maxPerDay', $value);
    }

    /**
     * Sets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
     * @param MaxPerSecond|null $value Value to set for the maxPerSecond property.
    */
    public function setMaxPerSecond(?MaxPerSecond $value): void {
        $this->getBackingStore()->set('maxPerSecond', $value);
    }

    /**
     * Sets the name property value. Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

}
