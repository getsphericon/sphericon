<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The Connection and sender selected for an SMS integration.
*/
class ConnectedSmsConfigInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConnectedSmsConfigInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConnectedSmsConfigInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConnectedSmsConfigInput {
        return new ConnectedSmsConfigInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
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
     * Gets the dependencies property value. The upstream settings that determine the available resources.
     * @return IntegrationOptionDependencies|null
    */
    public function getDependencies(): ?IntegrationOptionDependencies {
        $val = $this->getBackingStore()->get('dependencies');
        if (is_null($val) || $val instanceof IntegrationOptionDependencies) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dependencies'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'connectionId' => fn(ParseNode $n) => $o->setConnectionId($n->getStringValue()),
            'dependencies' => fn(ParseNode $n) => $o->setDependencies($n->getObjectValue([IntegrationOptionDependencies::class, 'createFromDiscriminatorValue'])),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(ConnectedSmsConfigInput_kind::class)),
        ];
    }

    /**
     * Gets the from property value. The sender identifier declared by the SMS Provider.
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
     * Gets the kind property value. The kind property
     * @return ConnectedSmsConfigInput_kind|null
    */
    public function getKind(): ?ConnectedSmsConfigInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof ConnectedSmsConfigInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('connectionId', $this->getConnectionId());
        $writer->writeObjectValue('dependencies', $this->getDependencies());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeEnumValue('kind', $this->getKind());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the connectionId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the connectionId property.
    */
    public function setConnectionId(?string $value): void {
        $this->getBackingStore()->set('connectionId', $value);
    }

    /**
     * Sets the dependencies property value. The upstream settings that determine the available resources.
     * @param IntegrationOptionDependencies|null $value Value to set for the dependencies property.
    */
    public function setDependencies(?IntegrationOptionDependencies $value): void {
        $this->getBackingStore()->set('dependencies', $value);
    }

    /**
     * Sets the from property value. The sender identifier declared by the SMS Provider.
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param ConnectedSmsConfigInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?ConnectedSmsConfigInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

}
