<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The settings and callback setup outcome for a Connection-backed SMS sender.
*/
class ConnectedSmsConfig implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConnectedSmsConfig and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConnectedSmsConfig
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConnectedSmsConfig {
        return new ConnectedSmsConfig();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the callbackSetup property value. How an SMS sender's callbacks reach the Integration's hook (ADR 0308).
     * @return CallbackSetup|null
    */
    public function getCallbackSetup(): ?CallbackSetup {
        $val = $this->getBackingStore()->get('callbackSetup');
        if (is_null($val) || $val instanceof CallbackSetup) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'callbackSetup'");
    }

    /**
     * Gets the connectionId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getConnectionId(): ?string {
        $val = $this->getBackingStore()->get('connectionId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectionId'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'callbackSetup' => fn(ParseNode $n) => $o->setCallbackSetup($n->getEnumValue(CallbackSetup::class)),
            'connectionId' => fn(ParseNode $n) => $o->setConnectionId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(ConnectedSmsConfig_kind::class)),
            'settings' => fn(ParseNode $n) => $o->setSettings($n->getObjectValue([SmsSenderSettings::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return ConnectedSmsConfig_kind|null
    */
    public function getKind(): ?ConnectedSmsConfig_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof ConnectedSmsConfig_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the settings property value. An SMS sender's settings: the object the Provider's SMS use schema describes (`from` and the fields it depends on).
     * @return SmsSenderSettings|null
    */
    public function getSettings(): ?SmsSenderSettings {
        $val = $this->getBackingStore()->get('settings');
        if (is_null($val) || $val instanceof SmsSenderSettings) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'settings'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('callbackSetup', $this->getCallbackSetup());
        $writer->writeStringValue('connectionId', $this->getConnectionId());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('settings', $this->getSettings());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the callbackSetup property value. How an SMS sender's callbacks reach the Integration's hook (ADR 0308).
     * @param CallbackSetup|null $value Value to set for the callbackSetup property.
    */
    public function setCallbackSetup(?CallbackSetup $value): void {
        $this->getBackingStore()->set('callbackSetup', $value);
    }

    /**
     * Sets the connectionId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the connectionId property.
    */
    public function setConnectionId(?string $value): void {
        $this->getBackingStore()->set('connectionId', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param ConnectedSmsConfig_kind|null $value Value to set for the kind property.
    */
    public function setKind(?ConnectedSmsConfig_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the settings property value. An SMS sender's settings: the object the Provider's SMS use schema describes (`from` and the fields it depends on).
     * @param SmsSenderSettings|null $value Value to set for the settings property.
    */
    public function setSettings(?SmsSenderSettings $value): void {
        $this->getBackingStore()->set('settings', $value);
    }

}
