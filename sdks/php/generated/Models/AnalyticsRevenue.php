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
 * Revenue of the whole Workspace
*/
class AnalyticsRevenue implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AnalyticsRevenue and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AnalyticsRevenue
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AnalyticsRevenue {
        return new AnalyticsRevenue();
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
     * Gets the current property value. The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
     * @return AnalyticsRevenueFigures|null
    */
    public function getCurrent(): ?AnalyticsRevenueFigures {
        $val = $this->getBackingStore()->get('current');
        if (is_null($val) || $val instanceof AnalyticsRevenueFigures) {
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
            'current' => fn(ParseNode $n) => $o->setCurrent($n->getObjectValue([AnalyticsRevenueFigures::class, 'createFromDiscriminatorValue'])),
            'previous' => fn(ParseNode $n) => $o->setPrevious($n->getObjectValue([AnalyticsRevenueFigures::class, 'createFromDiscriminatorValue'])),
            'reportingCurrency' => fn(ParseNode $n) => $o->setReportingCurrency($n->getObjectValue([CurrencyCode::class, 'createFromDiscriminatorValue'])),
            'series' => fn(ParseNode $n) => $o->setSeries($n->getCollectionOfObjectValues([AnalyticsRevenueFigures::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the previous property value. The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
     * @return AnalyticsRevenueFigures|null
    */
    public function getPrevious(): ?AnalyticsRevenueFigures {
        $val = $this->getBackingStore()->get('previous');
        if (is_null($val) || $val instanceof AnalyticsRevenueFigures) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'previous'");
    }

    /**
     * Gets the reportingCurrency property value. The Reporting currency, null until the first order or an owner or admin sets it; every figure is zero until then
     * @return CurrencyCode|null
    */
    public function getReportingCurrency(): ?CurrencyCode {
        $val = $this->getBackingStore()->get('reportingCurrency');
        if (is_null($val) || $val instanceof CurrencyCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reportingCurrency'");
    }

    /**
     * Gets the series property value. The period by `interval`, oldest first; absent without `interval`
     * @return array<AnalyticsRevenueFigures>|null
    */
    public function getSeries(): ?array {
        $val = $this->getBackingStore()->get('series');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AnalyticsRevenueFigures::class);
            /** @var array<AnalyticsRevenueFigures>|null $val */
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
        $writer->writeObjectValue('previous', $this->getPrevious());
        $writer->writeObjectValue('reportingCurrency', $this->getReportingCurrency());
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
     * Sets the current property value. The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
     * @param AnalyticsRevenueFigures|null $value Value to set for the current property.
    */
    public function setCurrent(?AnalyticsRevenueFigures $value): void {
        $this->getBackingStore()->set('current', $value);
    }

    /**
     * Sets the previous property value. The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
     * @param AnalyticsRevenueFigures|null $value Value to set for the previous property.
    */
    public function setPrevious(?AnalyticsRevenueFigures $value): void {
        $this->getBackingStore()->set('previous', $value);
    }

    /**
     * Sets the reportingCurrency property value. The Reporting currency, null until the first order or an owner or admin sets it; every figure is zero until then
     * @param CurrencyCode|null $value Value to set for the reportingCurrency property.
    */
    public function setReportingCurrency(?CurrencyCode $value): void {
        $this->getBackingStore()->set('reportingCurrency', $value);
    }

    /**
     * Sets the series property value. The period by `interval`, oldest first; absent without `interval`
     * @param array<AnalyticsRevenueFigures>|null $value Value to set for the series property.
    */
    public function setSeries(?array $value): void {
        $this->getBackingStore()->set('series', $value);
    }

}
