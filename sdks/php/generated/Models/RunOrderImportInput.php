<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

class RunOrderImportInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RunOrderImportInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RunOrderImportInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RunOrderImportInput {
        return new RunOrderImportInput();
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
            'parameters' => fn(ParseNode $n) => $o->setParameters($n->getObjectValue([ImportStreamParameters::class, 'createFromDiscriminatorValue'])),
            'restart' => fn(ParseNode $n) => $o->setRestart($n->getBooleanValue()),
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
     * Gets the restart property value. Start another run when the preceding run completed.
     * @return bool|null
    */
    public function getRestart(): ?bool {
        $val = $this->getBackingStore()->get('restart');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'restart'");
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
        $writer->writeObjectValue('parameters', $this->getParameters());
        $writer->writeBooleanValue('restart', $this->getRestart());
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
     * Sets the parameters property value. Named string values declared by the Import stream.
     * @param ImportStreamParameters|null $value Value to set for the parameters property.
    */
    public function setParameters(?ImportStreamParameters $value): void {
        $this->getBackingStore()->set('parameters', $value);
    }

    /**
     * Sets the restart property value. Start another run when the preceding run completed.
     * @param bool|null $value Value to set for the restart property.
    */
    public function setRestart(?bool $value): void {
        $this->getBackingStore()->set('restart', $value);
    }

    /**
     * Sets the syncMode property value. The syncMode property
     * @param string|null $value Value to set for the syncMode property.
    */
    public function setSyncMode(?string $value): void {
        $this->getBackingStore()->set('syncMode', $value);
    }

}
