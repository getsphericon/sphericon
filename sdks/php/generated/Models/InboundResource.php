<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The Inbound adapter an Integration reads its callbacks with, as saved
*/
class InboundResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new InboundResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return InboundResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): InboundResource {
        return new InboundResource();
    }

    /**
     * Gets the adapter property value. The adapter's name, as the Provider's manifest in the provider catalog lists it
     * @return string|null
    */
    public function getAdapter(): ?string {
        $val = $this->getBackingStore()->get('adapter');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'adapter'");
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'adapter' => fn(ParseNode $n) => $o->setAdapter($n->getStringValue()),
            'secretsRetiring' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setSecretsRetiring($val);
            },
            'secretsSet' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setSecretsSet($val);
            },
            'values' => fn(ParseNode $n) => $o->setValues($n->getObjectValue([InboundValues::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the secretsRetiring property value. The names of the secret fields that are rotating: their old value is still accepted
     * @return array<string>|null
    */
    public function getSecretsRetiring(): ?array {
        $val = $this->getBackingStore()->get('secretsRetiring');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'secretsRetiring'");
    }

    /**
     * Gets the secretsSet property value. The names of the secret fields that have a saved value, which no read shows
     * @return array<string>|null
    */
    public function getSecretsSet(): ?array {
        $val = $this->getBackingStore()->get('secretsSet');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'secretsSet'");
    }

    /**
     * Gets the values property value. The settings that are not secrets, by field name
     * @return InboundValues|null
    */
    public function getValues(): ?InboundValues {
        $val = $this->getBackingStore()->get('values');
        if (is_null($val) || $val instanceof InboundValues) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'values'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('adapter', $this->getAdapter());
        $writer->writeCollectionOfPrimitiveValues('secretsRetiring', $this->getSecretsRetiring());
        $writer->writeCollectionOfPrimitiveValues('secretsSet', $this->getSecretsSet());
        $writer->writeObjectValue('values', $this->getValues());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the adapter property value. The adapter's name, as the Provider's manifest in the provider catalog lists it
     * @param string|null $value Value to set for the adapter property.
    */
    public function setAdapter(?string $value): void {
        $this->getBackingStore()->set('adapter', $value);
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
     * Sets the secretsRetiring property value. The names of the secret fields that are rotating: their old value is still accepted
     * @param array<string>|null $value Value to set for the secretsRetiring property.
    */
    public function setSecretsRetiring(?array $value): void {
        $this->getBackingStore()->set('secretsRetiring', $value);
    }

    /**
     * Sets the secretsSet property value. The names of the secret fields that have a saved value, which no read shows
     * @param array<string>|null $value Value to set for the secretsSet property.
    */
    public function setSecretsSet(?array $value): void {
        $this->getBackingStore()->set('secretsSet', $value);
    }

    /**
     * Sets the values property value. The settings that are not secrets, by field name
     * @param InboundValues|null $value Value to set for the values property.
    */
    public function setValues(?InboundValues $value): void {
        $this->getBackingStore()->set('values', $value);
    }

}
