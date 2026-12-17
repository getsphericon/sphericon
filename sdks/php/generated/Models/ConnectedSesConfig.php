<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

class ConnectedSesConfig implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConnectedSesConfig and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConnectedSesConfig
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConnectedSesConfig {
        return new ConnectedSesConfig();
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
     * Gets the compatible property value. The compatible property
     * @return bool|null
    */
    public function getCompatible(): ?bool {
        $val = $this->getBackingStore()->get('compatible');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'compatible'");
    }

    /**
     * Gets the configurationSet property value. The configurationSet property
     * @return SesConfigurationSetName|null
    */
    public function getConfigurationSet(): ?SesConfigurationSetName {
        $val = $this->getBackingStore()->get('configurationSet');
        if (is_null($val) || $val instanceof SesConfigurationSetName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'configurationSet'");
    }

    /**
     * Gets the configurationSetMissing property value. The configurationSetMissing property
     * @return bool|null
    */
    public function getConfigurationSetMissing(): ?bool {
        $val = $this->getBackingStore()->get('configurationSetMissing');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'configurationSetMissing'");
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
            'compatible' => fn(ParseNode $n) => $o->setCompatible($n->getBooleanValue()),
            'configurationSet' => fn(ParseNode $n) => $o->setConfigurationSet($n->getObjectValue([SesConfigurationSetName::class, 'createFromDiscriminatorValue'])),
            'configurationSetMissing' => fn(ParseNode $n) => $o->setConfigurationSetMissing($n->getBooleanValue()),
            'connectionId' => fn(ParseNode $n) => $o->setConnectionId($n->getStringValue()),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'fromName' => fn(ParseNode $n) => $o->setFromName($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(ConnectedSesConfig_kind::class)),
        ];
    }

    /**
     * Gets the from property value. The from property
     * @return string|null
    */
    public function getFrom(): ?string {
        $val = $this->getBackingStore()->get('from');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'from'");
    }

    /**
     * Gets the fromName property value. The fromName property
     * @return string|null
    */
    public function getFromName(): ?string {
        $val = $this->getBackingStore()->get('fromName');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromName'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return ConnectedSesConfig_kind|null
    */
    public function getKind(): ?ConnectedSesConfig_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof ConnectedSesConfig_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('compatible', $this->getCompatible());
        $writer->writeObjectValue('configurationSet', $this->getConfigurationSet());
        $writer->writeBooleanValue('configurationSetMissing', $this->getConfigurationSetMissing());
        $writer->writeStringValue('connectionId', $this->getConnectionId());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeStringValue('fromName', $this->getFromName());
        $writer->writeEnumValue('kind', $this->getKind());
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
     * Sets the compatible property value. The compatible property
     * @param bool|null $value Value to set for the compatible property.
    */
    public function setCompatible(?bool $value): void {
        $this->getBackingStore()->set('compatible', $value);
    }

    /**
     * Sets the configurationSet property value. The configurationSet property
     * @param SesConfigurationSetName|null $value Value to set for the configurationSet property.
    */
    public function setConfigurationSet(?SesConfigurationSetName $value): void {
        $this->getBackingStore()->set('configurationSet', $value);
    }

    /**
     * Sets the configurationSetMissing property value. The configurationSetMissing property
     * @param bool|null $value Value to set for the configurationSetMissing property.
    */
    public function setConfigurationSetMissing(?bool $value): void {
        $this->getBackingStore()->set('configurationSetMissing', $value);
    }

    /**
     * Sets the connectionId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the connectionId property.
    */
    public function setConnectionId(?string $value): void {
        $this->getBackingStore()->set('connectionId', $value);
    }

    /**
     * Sets the from property value. The from property
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the fromName property value. The fromName property
     * @param string|null $value Value to set for the fromName property.
    */
    public function setFromName(?string $value): void {
        $this->getBackingStore()->set('fromName', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param ConnectedSesConfig_kind|null $value Value to set for the kind property.
    */
    public function setKind(?ConnectedSesConfig_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

}
