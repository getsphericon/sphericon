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
 * Saved progress for a Connection's historical order import.
*/
class OrderImportProgress implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OrderImportProgress and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OrderImportProgress
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OrderImportProgress {
        return new OrderImportProgress();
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
     * Gets the complete property value. The complete property
     * @return bool|null
    */
    public function getComplete(): ?bool {
        $val = $this->getBackingStore()->get('complete');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'complete'");
    }

    /**
     * Gets the failed property value. The failed property
     * @return bool|null
    */
    public function getFailed(): ?bool {
        $val = $this->getBackingStore()->get('failed');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'failed'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'complete' => fn(ParseNode $n) => $o->setComplete($n->getBooleanValue()),
            'failed' => fn(ParseNode $n) => $o->setFailed($n->getBooleanValue()),
            'parameters' => fn(ParseNode $n) => $o->setParameters($n->getObjectValue([ImportStreamParameters::class, 'createFromDiscriminatorValue'])),
            'processed' => fn(ParseNode $n) => $o->setProcessed($n->getIntegerValue()),
            'started' => fn(ParseNode $n) => $o->setStarted($n->getBooleanValue()),
            'syncMode' => fn(ParseNode $n) => $o->setSyncMode($n->getStringValue()),
        ];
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
     * Gets the processed property value. The processed property
     * @return int|null
    */
    public function getProcessed(): ?int {
        $val = $this->getBackingStore()->get('processed');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'processed'");
    }

    /**
     * Gets the started property value. The started property
     * @return bool|null
    */
    public function getStarted(): ?bool {
        $val = $this->getBackingStore()->get('started');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'started'");
    }

    /**
     * Gets the syncMode property value. The saved sync mode. Empty before a run is started.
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
        $writer->writeBooleanValue('complete', $this->getComplete());
        $writer->writeBooleanValue('failed', $this->getFailed());
        $writer->writeObjectValue('parameters', $this->getParameters());
        $writer->writeIntegerValue('processed', $this->getProcessed());
        $writer->writeBooleanValue('started', $this->getStarted());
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
     * Sets the complete property value. The complete property
     * @param bool|null $value Value to set for the complete property.
    */
    public function setComplete(?bool $value): void {
        $this->getBackingStore()->set('complete', $value);
    }

    /**
     * Sets the failed property value. The failed property
     * @param bool|null $value Value to set for the failed property.
    */
    public function setFailed(?bool $value): void {
        $this->getBackingStore()->set('failed', $value);
    }

    /**
     * Sets the parameters property value. Named string values declared by the Import stream.
     * @param ImportStreamParameters|null $value Value to set for the parameters property.
    */
    public function setParameters(?ImportStreamParameters $value): void {
        $this->getBackingStore()->set('parameters', $value);
    }

    /**
     * Sets the processed property value. The processed property
     * @param int|null $value Value to set for the processed property.
    */
    public function setProcessed(?int $value): void {
        $this->getBackingStore()->set('processed', $value);
    }

    /**
     * Sets the started property value. The started property
     * @param bool|null $value Value to set for the started property.
    */
    public function setStarted(?bool $value): void {
        $this->getBackingStore()->set('started', $value);
    }

    /**
     * Sets the syncMode property value. The saved sync mode. Empty before a run is started.
     * @param string|null $value Value to set for the syncMode property.
    */
    public function setSyncMode(?string $value): void {
        $this->getBackingStore()->set('syncMode', $value);
    }

}
