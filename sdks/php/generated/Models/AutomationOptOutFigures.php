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
 * What one Record opt-out step did in the current period, over every version that had it
*/
class AutomationOptOutFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationOptOutFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationOptOutFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationOptOutFigures {
        return new AutomationOptOutFigures();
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
     * Gets the done property value. Enrollments whose Contact the Step opted out, or found opted out already; one whose opt-out covered the Automation itself is counted here, as the Step completes and the Enrollment ends as exited
     * @return int|null
    */
    public function getDone(): ?int {
        $val = $this->getBackingStore()->get('done');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'done'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'done' => fn(ParseNode $n) => $o->setDone($n->getIntegerValue()),
            'skipped' => fn(ParseNode $n) => $o->setSkipped($n->getObjectValue([AutomationOptOutSkippedCounts::class, 'createFromDiscriminatorValue'])),
            'skippedTotal' => fn(ParseNode $n) => $o->setSkippedTotal($n->getIntegerValue()),
            'stepId' => fn(ParseNode $n) => $o->setStepId($n->getStringValue()),
        ];
    }

    /**
     * Gets the skipped property value. The skips by reason
     * @return AutomationOptOutSkippedCounts|null
    */
    public function getSkipped(): ?AutomationOptOutSkippedCounts {
        $val = $this->getBackingStore()->get('skipped');
        if (is_null($val) || $val instanceof AutomationOptOutSkippedCounts) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skipped'");
    }

    /**
     * Gets the skippedTotal property value. Enrollments the Step skipped, the sum of `skipped`
     * @return int|null
    */
    public function getSkippedTotal(): ?int {
        $val = $this->getBackingStore()->get('skippedTotal');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skippedTotal'");
    }

    /**
     * Gets the stepId property value. The Record opt-out step's id, the same in every version
     * @return string|null
    */
    public function getStepId(): ?string {
        $val = $this->getBackingStore()->get('stepId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'stepId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('done', $this->getDone());
        $writer->writeObjectValue('skipped', $this->getSkipped());
        $writer->writeIntegerValue('skippedTotal', $this->getSkippedTotal());
        $writer->writeStringValue('stepId', $this->getStepId());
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
     * Sets the done property value. Enrollments whose Contact the Step opted out, or found opted out already; one whose opt-out covered the Automation itself is counted here, as the Step completes and the Enrollment ends as exited
     * @param int|null $value Value to set for the done property.
    */
    public function setDone(?int $value): void {
        $this->getBackingStore()->set('done', $value);
    }

    /**
     * Sets the skipped property value. The skips by reason
     * @param AutomationOptOutSkippedCounts|null $value Value to set for the skipped property.
    */
    public function setSkipped(?AutomationOptOutSkippedCounts $value): void {
        $this->getBackingStore()->set('skipped', $value);
    }

    /**
     * Sets the skippedTotal property value. Enrollments the Step skipped, the sum of `skipped`
     * @param int|null $value Value to set for the skippedTotal property.
    */
    public function setSkippedTotal(?int $value): void {
        $this->getBackingStore()->set('skippedTotal', $value);
    }

    /**
     * Sets the stepId property value. The Record opt-out step's id, the same in every version
     * @param string|null $value Value to set for the stepId property.
    */
    public function setStepId(?string $value): void {
        $this->getBackingStore()->set('stepId', $value);
    }

}
