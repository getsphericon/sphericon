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
 * The enrollments that took one path of a fork, over every version that had it
*/
class AutomationPathFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationPathFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationPathFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationPathFigures {
        return new AutomationPathFigures();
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
     * Gets the enrollments property value. Enrollments that took the path
     * @return int|null
    */
    public function getEnrollments(): ?int {
        $val = $this->getBackingStore()->get('enrollments');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enrollments'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'enrollments' => fn(ParseNode $n) => $o->setEnrollments($n->getIntegerValue()),
            'goalReached' => fn(ParseNode $n) => $o->setGoalReached($n->getIntegerValue()),
            'pathId' => fn(ParseNode $n) => $o->setPathId($n->getStringValue()),
            'stepId' => fn(ParseNode $n) => $o->setStepId($n->getStringValue()),
        ];
    }

    /**
     * Gets the goalReached property value. Enrollments among them that ended because their goal event was recorded
     * @return int|null
    */
    public function getGoalReached(): ?int {
        $val = $this->getBackingStore()->get('goalReached');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'goalReached'");
    }

    /**
     * Gets the pathId property value. The path's id, the same in every version
     * @return string|null
    */
    public function getPathId(): ?string {
        $val = $this->getBackingStore()->get('pathId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'pathId'");
    }

    /**
     * Gets the stepId property value. The fork's Step id, the same in every version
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
        $writer->writeIntegerValue('enrollments', $this->getEnrollments());
        $writer->writeIntegerValue('goalReached', $this->getGoalReached());
        $writer->writeStringValue('pathId', $this->getPathId());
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
     * Sets the enrollments property value. Enrollments that took the path
     * @param int|null $value Value to set for the enrollments property.
    */
    public function setEnrollments(?int $value): void {
        $this->getBackingStore()->set('enrollments', $value);
    }

    /**
     * Sets the goalReached property value. Enrollments among them that ended because their goal event was recorded
     * @param int|null $value Value to set for the goalReached property.
    */
    public function setGoalReached(?int $value): void {
        $this->getBackingStore()->set('goalReached', $value);
    }

    /**
     * Sets the pathId property value. The path's id, the same in every version
     * @param string|null $value Value to set for the pathId property.
    */
    public function setPathId(?string $value): void {
        $this->getBackingStore()->set('pathId', $value);
    }

    /**
     * Sets the stepId property value. The fork's Step id, the same in every version
     * @param string|null $value Value to set for the stepId property.
    */
    public function setStepId(?string $value): void {
        $this->getBackingStore()->set('stepId', $value);
    }

}
