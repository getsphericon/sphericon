<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

class SyncRun implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SyncRun and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SyncRun
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SyncRun {
        return new SyncRun();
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
     * Gets the counts property value. What the run has applied up to its last committed page.
     * @return StreamImportProgress|null
    */
    public function getCounts(): ?StreamImportProgress {
        $val = $this->getBackingStore()->get('counts');
        if (is_null($val) || $val instanceof StreamImportProgress) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'counts'");
    }

    /**
     * Gets the error property value. The last failed read: of a failed run, or of a running one that waits to try again.
     * @return SyncRunError|null
    */
    public function getError(): ?SyncRunError {
        $val = $this->getBackingStore()->get('error');
        if (is_null($val) || $val instanceof SyncRunError) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'error'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'counts' => fn(ParseNode $n) => $o->setCounts($n->getObjectValue([StreamImportProgress::class, 'createFromDiscriminatorValue'])),
            'error' => fn(ParseNode $n) => $o->setError($n->getObjectValue([SyncRunError::class, 'createFromDiscriminatorValue'])),
            'finishedAt' => fn(ParseNode $n) => $o->setFinishedAt($n->getDateTimeValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SyncRunKind::class)),
            'lastSkipped' => fn(ParseNode $n) => $o->setLastSkipped($n->getObjectValue([SyncRunSkippedRecord::class, 'createFromDiscriminatorValue'])),
            'runState' => fn(ParseNode $n) => $o->setRunState($n->getEnumValue(SyncRunState::class)),
            'startedAt' => fn(ParseNode $n) => $o->setStartedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the finishedAt property value. Left out while the run goes on.
     * @return DateTime|null
    */
    public function getFinishedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('finishedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'finishedAt'");
    }

    /**
     * Gets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the kind property value. What started a Sync run: a Member's import, or the schedule's reconciliation.
     * @return SyncRunKind|null
    */
    public function getKind(): ?SyncRunKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SyncRunKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the lastSkipped property value. The last record of the run the app refused. The run skipped it and went on.
     * @return SyncRunSkippedRecord|null
    */
    public function getLastSkipped(): ?SyncRunSkippedRecord {
        $val = $this->getBackingStore()->get('lastSkipped');
        if (is_null($val) || $val instanceof SyncRunSkippedRecord) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lastSkipped'");
    }

    /**
     * Gets the runState property value. Where a Sync run stands, or how it ended.
     * @return SyncRunState|null
    */
    public function getRunState(): ?SyncRunState {
        $val = $this->getBackingStore()->get('runState');
        if (is_null($val) || $val instanceof SyncRunState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'runState'");
    }

    /**
     * Gets the startedAt property value. The startedAt property
     * @return DateTime|null
    */
    public function getStartedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('startedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'startedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('counts', $this->getCounts());
        $writer->writeObjectValue('error', $this->getError());
        $writer->writeDateTimeValue('finishedAt', $this->getFinishedAt());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('lastSkipped', $this->getLastSkipped());
        $writer->writeEnumValue('runState', $this->getRunState());
        $writer->writeDateTimeValue('startedAt', $this->getStartedAt());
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
     * Sets the counts property value. What the run has applied up to its last committed page.
     * @param StreamImportProgress|null $value Value to set for the counts property.
    */
    public function setCounts(?StreamImportProgress $value): void {
        $this->getBackingStore()->set('counts', $value);
    }

    /**
     * Sets the error property value. The last failed read: of a failed run, or of a running one that waits to try again.
     * @param SyncRunError|null $value Value to set for the error property.
    */
    public function setError(?SyncRunError $value): void {
        $this->getBackingStore()->set('error', $value);
    }

    /**
     * Sets the finishedAt property value. Left out while the run goes on.
     * @param DateTime|null $value Value to set for the finishedAt property.
    */
    public function setFinishedAt(?DateTime $value): void {
        $this->getBackingStore()->set('finishedAt', $value);
    }

    /**
     * Sets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the kind property value. What started a Sync run: a Member's import, or the schedule's reconciliation.
     * @param SyncRunKind|null $value Value to set for the kind property.
    */
    public function setKind(?SyncRunKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the lastSkipped property value. The last record of the run the app refused. The run skipped it and went on.
     * @param SyncRunSkippedRecord|null $value Value to set for the lastSkipped property.
    */
    public function setLastSkipped(?SyncRunSkippedRecord $value): void {
        $this->getBackingStore()->set('lastSkipped', $value);
    }

    /**
     * Sets the runState property value. Where a Sync run stands, or how it ended.
     * @param SyncRunState|null $value Value to set for the runState property.
    */
    public function setRunState(?SyncRunState $value): void {
        $this->getBackingStore()->set('runState', $value);
    }

    /**
     * Sets the startedAt property value. The startedAt property
     * @param DateTime|null $value Value to set for the startedAt property.
    */
    public function setStartedAt(?DateTime $value): void {
        $this->getBackingStore()->set('startedAt', $value);
    }

}
