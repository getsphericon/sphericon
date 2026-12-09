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
 * An automation's results over a period of Report days, read from its enrollments, with theperiod just before it to compare with
*/
class AutomationResults implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationResults and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationResults
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationResults {
        return new AutomationResults();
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
     * Gets the current property value. The period ending today
     * @return AutomationPeriodResults|null
    */
    public function getCurrent(): ?AutomationPeriodResults {
        $val = $this->getBackingStore()->get('current');
        if (is_null($val) || $val instanceof AutomationPeriodResults) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'current'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'current' => fn(ParseNode $n) => $o->setCurrent($n->getObjectValue([AutomationPeriodResults::class, 'createFromDiscriminatorValue'])),
            'period' => fn(ParseNode $n) => $o->setPeriod($n->getEnumValue(AutomationReportPeriod::class)),
            'previous' => fn(ParseNode $n) => $o->setPrevious($n->getObjectValue([AutomationPeriodResults::class, 'createFromDiscriminatorValue'])),
            'series' => fn(ParseNode $n) => $o->setSeries($n->getCollectionOfObjectValues([AutomationResultsPoint::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the period property value. The period the results are read over
     * @return AutomationReportPeriod|null
    */
    public function getPeriod(): ?AutomationReportPeriod {
        $val = $this->getBackingStore()->get('period');
        if (is_null($val) || $val instanceof AutomationReportPeriod) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'period'");
    }

    /**
     * Gets the previous property value. As many Report days just before it
     * @return AutomationPeriodResults|null
    */
    public function getPrevious(): ?AutomationPeriodResults {
        $val = $this->getBackingStore()->get('previous');
        if (is_null($val) || $val instanceof AutomationPeriodResults) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'previous'");
    }

    /**
     * Gets the series property value. The current period by Report day, oldest first, a day with nothing at zero
     * @return array<AutomationResultsPoint>|null
    */
    public function getSeries(): ?array {
        $val = $this->getBackingStore()->get('series');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationResultsPoint::class);
            /** @var array<AutomationResultsPoint>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'series'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('current', $this->getCurrent());
        $writer->writeEnumValue('period', $this->getPeriod());
        $writer->writeObjectValue('previous', $this->getPrevious());
        $writer->writeCollectionOfObjectValues('series', $this->getSeries());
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
     * Sets the current property value. The period ending today
     * @param AutomationPeriodResults|null $value Value to set for the current property.
    */
    public function setCurrent(?AutomationPeriodResults $value): void {
        $this->getBackingStore()->set('current', $value);
    }

    /**
     * Sets the period property value. The period the results are read over
     * @param AutomationReportPeriod|null $value Value to set for the period property.
    */
    public function setPeriod(?AutomationReportPeriod $value): void {
        $this->getBackingStore()->set('period', $value);
    }

    /**
     * Sets the previous property value. As many Report days just before it
     * @param AutomationPeriodResults|null $value Value to set for the previous property.
    */
    public function setPrevious(?AutomationPeriodResults $value): void {
        $this->getBackingStore()->set('previous', $value);
    }

    /**
     * Sets the series property value. The current period by Report day, oldest first, a day with nothing at zero
     * @param array<AutomationResultsPoint>|null $value Value to set for the series property.
    */
    public function setSeries(?array $value): void {
        $this->getBackingStore()->set('series', $value);
    }

}
