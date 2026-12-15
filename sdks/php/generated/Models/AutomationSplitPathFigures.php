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
 * One path of a Split over the version read
*/
class AutomationSplitPathFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationSplitPathFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationSplitPathFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationSplitPathFigures {
        return new AutomationSplitPathFigures();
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
     * Gets the conversions property value. Counted enrollments whose contact recorded the version's goal action within the Conversion window after leaving the Split, whatever the enrollment did afterwards. Absent when the version has no goal
     * @return int|null
    */
    public function getConversions(): ?int {
        $val = $this->getBackingStore()->get('conversions');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'conversions'");
    }

    /**
     * Gets the counted property value. Enrollments among them that left the Split at least the Conversion window ago: the ones read
     * @return int|null
    */
    public function getCounted(): ?int {
        $val = $this->getBackingStore()->get('counted');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'counted'");
    }

    /**
     * Gets the enrollments property value. Enrollments of the version that took the path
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
            'conversions' => fn(ParseNode $n) => $o->setConversions($n->getIntegerValue()),
            'counted' => fn(ParseNode $n) => $o->setCounted($n->getIntegerValue()),
            'enrollments' => fn(ParseNode $n) => $o->setEnrollments($n->getIntegerValue()),
            'pathId' => fn(ParseNode $n) => $o->setPathId($n->getStringValue()),
        ];
    }

    /**
     * Gets the pathId property value. The path's id, the same in every version that has it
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('conversions', $this->getConversions());
        $writer->writeIntegerValue('counted', $this->getCounted());
        $writer->writeIntegerValue('enrollments', $this->getEnrollments());
        $writer->writeStringValue('pathId', $this->getPathId());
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
     * Sets the conversions property value. Counted enrollments whose contact recorded the version's goal action within the Conversion window after leaving the Split, whatever the enrollment did afterwards. Absent when the version has no goal
     * @param int|null $value Value to set for the conversions property.
    */
    public function setConversions(?int $value): void {
        $this->getBackingStore()->set('conversions', $value);
    }

    /**
     * Sets the counted property value. Enrollments among them that left the Split at least the Conversion window ago: the ones read
     * @param int|null $value Value to set for the counted property.
    */
    public function setCounted(?int $value): void {
        $this->getBackingStore()->set('counted', $value);
    }

    /**
     * Sets the enrollments property value. Enrollments of the version that took the path
     * @param int|null $value Value to set for the enrollments property.
    */
    public function setEnrollments(?int $value): void {
        $this->getBackingStore()->set('enrollments', $value);
    }

    /**
     * Sets the pathId property value. The path's id, the same in every version that has it
     * @param string|null $value Value to set for the pathId property.
    */
    public function setPathId(?string $value): void {
        $this->getBackingStore()->set('pathId', $value);
    }

}
