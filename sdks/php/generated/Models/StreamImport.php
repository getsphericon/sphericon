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
 * The saved configuration and the run of one Import stream.
*/
class StreamImport implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new StreamImport and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return StreamImport
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): StreamImport {
        return new StreamImport();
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
            'progress' => fn(ParseNode $n) => $o->setProgress($n->getObjectValue([StreamImportProgress::class, 'createFromDiscriminatorValue'])),
            'state' => fn(ParseNode $n) => $o->setState($n->getEnumValue(StreamImportState::class)),
            'syncMode' => fn(ParseNode $n) => $o->setSyncMode($n->getStringValue()),
        ];
    }

    /**
     * Gets the fields property value. The fields property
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
     * Gets the mode property value. Which fields a stream of customers takes; `disabled` for other streams until they are saved.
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
     * Gets the progress property value. What the run has applied up to its last committed page.
     * @return StreamImportProgress|null
    */
    public function getProgress(): ?StreamImportProgress {
        $val = $this->getBackingStore()->get('progress');
        if (is_null($val) || $val instanceof StreamImportProgress) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'progress'");
    }

    /**
     * Gets the state property value. Where a stream's import stands.
     * @return StreamImportState|null
    */
    public function getState(): ?StreamImportState {
        $val = $this->getBackingStore()->get('state');
        if (is_null($val) || $val instanceof StreamImportState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'state'");
    }

    /**
     * Gets the syncMode property value. The saved sync mode. Empty before the configuration is saved.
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
        $writer->writeObjectValue('progress', $this->getProgress());
        $writer->writeEnumValue('state', $this->getState());
        $writer->writeStringValue('syncMode', $this->getSyncMode());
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
     * Sets the fields property value. The fields property
     * @param array<string>|null $value Value to set for the fields property.
    */
    public function setFields(?array $value): void {
        $this->getBackingStore()->set('fields', $value);
    }

    /**
     * Sets the mode property value. Which fields a stream of customers takes; `disabled` for other streams until they are saved.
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
     * Sets the progress property value. What the run has applied up to its last committed page.
     * @param StreamImportProgress|null $value Value to set for the progress property.
    */
    public function setProgress(?StreamImportProgress $value): void {
        $this->getBackingStore()->set('progress', $value);
    }

    /**
     * Sets the state property value. Where a stream's import stands.
     * @param StreamImportState|null $value Value to set for the state property.
    */
    public function setState(?StreamImportState $value): void {
        $this->getBackingStore()->set('state', $value);
    }

    /**
     * Sets the syncMode property value. The saved sync mode. Empty before the configuration is saved.
     * @param string|null $value Value to set for the syncMode property.
    */
    public function setSyncMode(?string $value): void {
        $this->getBackingStore()->set('syncMode', $value);
    }

}
