<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

class SetStreamImportInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SetStreamImportInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SetStreamImportInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SetStreamImportInput {
        return new SetStreamImportInput();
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
            'fields' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setFields($val);
            },
            'mode' => fn(ParseNode $n) => $o->setMode($n->getEnumValue(CustomerImportMode::class)),
            'parameters' => fn(ParseNode $n) => $o->setParameters($n->getObjectValue([ImportStreamParameters::class, 'createFromDiscriminatorValue'])),
            'syncMode' => fn(ParseNode $n) => $o->setSyncMode($n->getStringValue()),
        ];
    }

    /**
     * Gets the fields property value. The fields of the `manual` mode; left out, they keep their value.
     * @return array<string>|null
    */
    public function getFields(): ?array {
        $val = $this->getBackingStore()->get('fields');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fields'");
    }

    /**
     * Gets the mode property value. Required the first time for a stream of customers; left out, it keeps its value.
     * @return CustomerImportMode|null
    */
    public function getMode(): ?CustomerImportMode {
        $val = $this->getBackingStore()->get('mode');
        if (is_null($val) || $val instanceof CustomerImportMode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'mode'");
    }

    /**
     * Gets the parameters property value. Named string values declared by the Import stream.
     * @return ImportStreamParameters|null
    */
    public function getParameters(): ?ImportStreamParameters {
        $val = $this->getBackingStore()->get('parameters');
        if (is_null($val) || $val instanceof ImportStreamParameters) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'parameters'");
    }

    /**
     * Gets the syncMode property value. The syncMode property
     * @return string|null
    */
    public function getSyncMode(): ?string {
        $val = $this->getBackingStore()->get('syncMode');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'syncMode'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfPrimitiveValues('fields', $this->getFields());
        $writer->writeEnumValue('mode', $this->getMode());
        $writer->writeObjectValue('parameters', $this->getParameters());
        $writer->writeStringValue('syncMode', $this->getSyncMode());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the fields property value. The fields of the `manual` mode; left out, they keep their value.
     * @param array<string>|null $value Value to set for the fields property.
    */
    public function setFields(?array $value): void {
        $this->getBackingStore()->set('fields', $value);
    }

    /**
     * Sets the mode property value. Required the first time for a stream of customers; left out, it keeps its value.
     * @param CustomerImportMode|null $value Value to set for the mode property.
    */
    public function setMode(?CustomerImportMode $value): void {
        $this->getBackingStore()->set('mode', $value);
    }

    /**
     * Sets the parameters property value. Named string values declared by the Import stream.
     * @param ImportStreamParameters|null $value Value to set for the parameters property.
    */
    public function setParameters(?ImportStreamParameters $value): void {
        $this->getBackingStore()->set('parameters', $value);
    }

    /**
     * Sets the syncMode property value. The syncMode property
     * @param string|null $value Value to set for the syncMode property.
    */
    public function setSyncMode(?string $value): void {
        $this->getBackingStore()->set('syncMode', $value);
    }

}
