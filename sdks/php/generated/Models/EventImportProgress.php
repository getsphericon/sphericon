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
 * Progress committed for a single historical Event stream.
*/
class EventImportProgress implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventImportProgress and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventImportProgress
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventImportProgress {
        return new EventImportProgress();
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
            'recorded' => fn(ParseNode $n) => $o->setRecorded($n->getIntegerValue()),
            'skipped' => fn(ParseNode $n) => $o->setSkipped($n->getIntegerValue()),
            'started' => fn(ParseNode $n) => $o->setStarted($n->getBooleanValue()),
        ];
    }

    /**
     * Gets the recorded property value. The recorded property
     * @return int|null
    */
    public function getRecorded(): ?int {
        $val = $this->getBackingStore()->get('recorded');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recorded'");
    }

    /**
     * Gets the skipped property value. The skipped property
     * @return int|null
    */
    public function getSkipped(): ?int {
        $val = $this->getBackingStore()->get('skipped');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skipped'");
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('complete', $this->getComplete());
        $writer->writeBooleanValue('failed', $this->getFailed());
        $writer->writeIntegerValue('recorded', $this->getRecorded());
        $writer->writeIntegerValue('skipped', $this->getSkipped());
        $writer->writeBooleanValue('started', $this->getStarted());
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
     * Sets the recorded property value. The recorded property
     * @param int|null $value Value to set for the recorded property.
    */
    public function setRecorded(?int $value): void {
        $this->getBackingStore()->set('recorded', $value);
    }

    /**
     * Sets the skipped property value. The skipped property
     * @param int|null $value Value to set for the skipped property.
    */
    public function setSkipped(?int $value): void {
        $this->getBackingStore()->set('skipped', $value);
    }

    /**
     * Sets the started property value. The started property
     * @param bool|null $value Value to set for the started property.
    */
    public function setStarted(?bool $value): void {
        $this->getBackingStore()->set('started', $value);
    }

}
