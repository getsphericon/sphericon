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

/**
 * Observation of the current Segment Trigger. Present while that Trigger is active.
*/
class SegmentObservation implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SegmentObservation and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SegmentObservation
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SegmentObservation {
        return new SegmentObservation();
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
            'gapAt' => fn(ParseNode $n) => $o->setGapAt($n->getDateTimeValue()),
            'observedAt' => fn(ParseNode $n) => $o->setObservedAt($n->getDateTimeValue()),
            'startedAt' => fn(ParseNode $n) => $o->setStartedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the gapAt property value. The most recent reset after an observation gap longer than 24 hours.
     * @return DateTime|null
    */
    public function getGapAt(): ?DateTime {
        $val = $this->getBackingStore()->get('gapAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'gapAt'");
    }

    /**
     * Gets the observedAt property value. Last completed observation. Unset while the initial baseline is being established.
     * @return DateTime|null
    */
    public function getObservedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('observedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'observedAt'");
    }

    /**
     * Gets the startedAt property value. When this active observation started.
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
        $writer->writeDateTimeValue('gapAt', $this->getGapAt());
        $writer->writeDateTimeValue('observedAt', $this->getObservedAt());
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
     * Sets the gapAt property value. The most recent reset after an observation gap longer than 24 hours.
     * @param DateTime|null $value Value to set for the gapAt property.
    */
    public function setGapAt(?DateTime $value): void {
        $this->getBackingStore()->set('gapAt', $value);
    }

    /**
     * Sets the observedAt property value. Last completed observation. Unset while the initial baseline is being established.
     * @param DateTime|null $value Value to set for the observedAt property.
    */
    public function setObservedAt(?DateTime $value): void {
        $this->getBackingStore()->set('observedAt', $value);
    }

    /**
     * Sets the startedAt property value. When this active observation started.
     * @param DateTime|null $value Value to set for the startedAt property.
    */
    public function setStartedAt(?DateTime $value): void {
        $this->getBackingStore()->set('startedAt', $value);
    }

}
