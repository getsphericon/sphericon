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
 * Composed type wrapper for classes ConnectedSmsConfig, GenericConfig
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
            if ('connectedSms' === $mappingValue) {
                $result->setConnectedSmsConfig(new ConnectedSmsConfig());
            } else if ('generic' === $mappingValue) {
                $result->setGenericConfig(new GenericConfig());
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getConnectedSmsConfig() !== null) {
            return $this->getConnectedSmsConfig()->getFieldDeserializers();
        } else if ($this->getGenericConfig() !== null) {
            return $this->getGenericConfig()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the GenericConfig property value. Composed type representation for type GenericConfig
     * @return GenericConfig|null
    */
    public function getGenericConfig(): ?GenericConfig {
        $val = $this->getBackingStore()->get('genericConfig');
        if (is_null($val) || $val instanceof GenericConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'genericConfig'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getConnectedSmsConfig() !== null) {
            $writer->writeObjectValue(null, $this->getConnectedSmsConfig());
        } else if ($this->getGenericConfig() !== null) {
            $writer->writeObjectValue(null, $this->getGenericConfig());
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
     * Sets the ConnectedSmsConfig property value. Composed type representation for type ConnectedSmsConfig
     * @param ConnectedSmsConfig|null $value Value to set for the ConnectedSmsConfig property.
    */
    public function setConnectedSmsConfig(?ConnectedSmsConfig $value): void {
        $this->getBackingStore()->set('connectedSmsConfig', $value);
    }

    /**
     * Sets the GenericConfig property value. Composed type representation for type GenericConfig
     * @param GenericConfig|null $value Value to set for the GenericConfig property.
    */
    public function setGenericConfig(?GenericConfig $value): void {
        $this->getBackingStore()->set('genericConfig', $value);
    }

}
