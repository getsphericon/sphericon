<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Update an Integration. Omit `config` to keep stored credentials; blank secret fields inside it keep the stored secret.
*/
class UpdateIntegrationInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new UpdateIntegrationInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return UpdateIntegrationInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): UpdateIntegrationInput {
        return new UpdateIntegrationInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the config property value. Provider config submitted by the caller, discriminated by `kind`.
     * @return IntegrationConfigInput|null
    */
    public function getConfig(): ?IntegrationConfigInput {
        $val = $this->getBackingStore()->get('config');
        if (is_null($val) || $val instanceof IntegrationConfigInput) {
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
            'config' => fn(ParseNode $n) => $o->setConfig($n->getObjectValue([IntegrationConfigInput::class, 'createFromDiscriminatorValue'])),
            'enabled' => fn(ParseNode $n) => $o->setEnabled($n->getBooleanValue()),
            'isDefault' => fn(ParseNode $n) => $o->setIsDefault($n->getBooleanValue()),
            'maxPerDay' => fn(ParseNode $n) => $o->setMaxPerDay($n->getIntegerValue()),
            'maxPerSecond' => fn(ParseNode $n) => $o->setMaxPerSecond($n->getIntegerValue()),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'params' => fn(ParseNode $n) => $o->setParams($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'preset' => fn(ParseNode $n) => $o->setPreset($n->getStringValue()),
            'retireSecrets' => fn(ParseNode $n) => $o->setRetireSecrets($n->getBooleanValue()),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the isDefault property value. The isDefault property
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
     * Gets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); null clears the limit, omit to keep. An SES Integration with an `endpoint` cannot be left without it
     * @return int|null
    */
    public function getMaxPerDay(): ?int {
        $val = $this->getBackingStore()->get('maxPerDay');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'maxPerDay'");
    }

    /**
     * Gets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); null clears the limit, omit to keep. An SES Integration with an `endpoint` cannot be left without it
     * @return int|null
    */
    public function getMaxPerSecond(): ?int {
        $val = $this->getBackingStore()->get('maxPerSecond');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'maxPerSecond'");
    }

    /**
     * Gets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (422).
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
     * Gets the params property value. The Preset's params. A secret that is blank, omitted or `********` stays as saved; a new value rotates it (the old one stays valid until retired): a Twilio integration's `auth_token` rotates this way, leaving its send credentials as they are. A Telegram integration takes none
     * @return JsonObject|null
    */
    public function getParams(): ?JsonObject {
        $val = $this->getBackingStore()->get('params');
        if (is_null($val) || $val instanceof JsonObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'params'");
    }

    /**
     * Gets the preset property value. Name of a Preset from `presets_list`; null removes it. Changing it requires `params` in full: no secret carries over. A Telegram or Twilio integration's Preset is fixed, and no other integration takes the `telegram` or the `twilio` Preset
     * @return string|null
    */
    public function getPreset(): ?string {
        $val = $this->getBackingStore()->get('preset');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'preset'");
    }

    /**
     * Gets the retireSecrets property value. Stop accepting the retiring value of every rotating secret
     * @return bool|null
    */
    public function getRetireSecrets(): ?bool {
        $val = $this->getBackingStore()->get('retireSecrets');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'retireSecrets'");
    }

    /**
     * Gets the revision property value. The integration's `revision` the edit was made on (ADR 0119): the one it was read with
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('config', $this->getConfig());
        $writer->writeBooleanValue('enabled', $this->getEnabled());
        $writer->writeBooleanValue('isDefault', $this->getIsDefault());
        $writer->writeIntegerValue('maxPerDay', $this->getMaxPerDay());
        $writer->writeIntegerValue('maxPerSecond', $this->getMaxPerSecond());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeObjectValue('params', $this->getParams());
        $writer->writeStringValue('preset', $this->getPreset());
        $writer->writeBooleanValue('retireSecrets', $this->getRetireSecrets());
        $writer->writeIntegerValue('revision', $this->getRevision());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the config property value. Provider config submitted by the caller, discriminated by `kind`.
     * @param IntegrationConfigInput|null $value Value to set for the config property.
    */
    public function setConfig(?IntegrationConfigInput $value): void {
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
     * Sets the isDefault property value. The isDefault property
     * @param bool|null $value Value to set for the isDefault property.
    */
    public function setIsDefault(?bool $value): void {
        $this->getBackingStore()->set('isDefault', $value);
    }

    /**
     * Sets the maxPerDay property value. Provider limit: most messages per rolling 24 hours (1 to 100 000 000); null clears the limit, omit to keep. An SES Integration with an `endpoint` cannot be left without it
     * @param int|null $value Value to set for the maxPerDay property.
    */
    public function setMaxPerDay(?int $value): void {
        $this->getBackingStore()->set('maxPerDay', $value);
    }

    /**
     * Sets the maxPerSecond property value. Provider limit: most messages per second (1 to 10 000); null clears the limit, omit to keep. An SES Integration with an `endpoint` cannot be left without it
     * @param int|null $value Value to set for the maxPerSecond property.
    */
    public function setMaxPerSecond(?int $value): void {
        $this->getBackingStore()->set('maxPerSecond', $value);
    }

    /**
     * Sets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (422).
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the params property value. The Preset's params. A secret that is blank, omitted or `********` stays as saved; a new value rotates it (the old one stays valid until retired): a Twilio integration's `auth_token` rotates this way, leaving its send credentials as they are. A Telegram integration takes none
     * @param JsonObject|null $value Value to set for the params property.
    */
    public function setParams(?JsonObject $value): void {
        $this->getBackingStore()->set('params', $value);
    }

    /**
     * Sets the preset property value. Name of a Preset from `presets_list`; null removes it. Changing it requires `params` in full: no secret carries over. A Telegram or Twilio integration's Preset is fixed, and no other integration takes the `telegram` or the `twilio` Preset
     * @param string|null $value Value to set for the preset property.
    */
    public function setPreset(?string $value): void {
        $this->getBackingStore()->set('preset', $value);
    }

    /**
     * Sets the retireSecrets property value. Stop accepting the retiring value of every rotating secret
     * @param bool|null $value Value to set for the retireSecrets property.
    */
    public function setRetireSecrets(?bool $value): void {
        $this->getBackingStore()->set('retireSecrets', $value);
    }

    /**
     * Sets the revision property value. The integration's `revision` the edit was made on (ADR 0119): the one it was read with
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

}
