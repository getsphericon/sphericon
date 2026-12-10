<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\ParseNodeHelper;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes AutomationPeriodResults_averageDurationSecondsMember1, int
*/
class AutomationPeriodResults_averageDurationSeconds implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationPeriodResults_averageDurationSeconds and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationPeriodResults_averageDurationSeconds
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationPeriodResults_averageDurationSeconds {
        $result = new AutomationPeriodResults_averageDurationSeconds();
        if ($parseNode->getIntegerValue() !== null) {
            $result->setInt64($parseNode->getIntegerValue());
        } else {
            $result->setAutomationPeriodResultsAverageDurationSecondsMember1(new AutomationPeriodResults_averageDurationSecondsMember1());
        }
        return $result;
    }

    /**
     * Gets the AutomationPeriodResults_averageDurationSecondsMember1 property value. Composed type representation for type AutomationPeriodResults_averageDurationSecondsMember1
     * @return AutomationPeriodResults_averageDurationSecondsMember1|null
    */
    public function getAutomationPeriodResultsAverageDurationSecondsMember1(): ?AutomationPeriodResults_averageDurationSecondsMember1 {
        $val = $this->getBackingStore()->get('automationPeriodResults_averageDurationSecondsMember1');
        if (is_null($val) || $val instanceof AutomationPeriodResults_averageDurationSecondsMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationPeriodResults_averageDurationSecondsMember1'");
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
        if ($this->getAutomationPeriodResultsAverageDurationSecondsMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getAutomationPeriodResultsAverageDurationSecondsMember1());
        }
        return [];
    }

    /**
     * Gets the int64 property value. Composed type representation for type int
     * @return int|null
    */
    public function getInt64(): ?int {
        $val = $this->getBackingStore()->get('int64');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'int64'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getInt64() !== null) {
            $writer->writeIntegerValue(null, $this->getInt64());
        } else {
            $writer->writeObjectValue(null, $this->getAutomationPeriodResultsAverageDurationSecondsMember1());
        }
    }

    /**
     * Sets the AutomationPeriodResults_averageDurationSecondsMember1 property value. Composed type representation for type AutomationPeriodResults_averageDurationSecondsMember1
     * @param AutomationPeriodResults_averageDurationSecondsMember1|null $value Value to set for the AutomationPeriodResults_averageDurationSecondsMember1 property.
    */
    public function setAutomationPeriodResultsAverageDurationSecondsMember1(?AutomationPeriodResults_averageDurationSecondsMember1 $value): void {
        $this->getBackingStore()->set('automationPeriodResults_averageDurationSecondsMember1', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the int64 property value. Composed type representation for type int
     * @param int|null $value Value to set for the int64 property.
    */
    public function setInt64(?int $value): void {
        $this->getBackingStore()->set('int64', $value);
    }

}
