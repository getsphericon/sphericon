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
 * One period of the Control group, from when it was set until it was reset or turned off (nullwhile it runs): the Contacts of each side and their Orders over the period, read from the OrderMovements and never stored. A Contact counts on its side from its creation, as long as it wascreated before the period ended.
*/
class ControlGroupPeriodReport implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ControlGroupPeriodReport and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ControlGroupPeriodReport
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ControlGroupPeriodReport {
        return new ControlGroupPeriodReport();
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
     * Gets the controlGroupContacts property value. The Contacts in the Control group
     * @return int|null
    */
    public function getControlGroupContacts(): ?int {
        $val = $this->getBackingStore()->get('controlGroupContacts');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'controlGroupContacts'");
    }

    /**
     * Gets the endedAt property value. When it ended; null for the period that runs now
     * @return Timestamp|null
    */
    public function getEndedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('endedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'endedAt'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'controlGroupContacts' => fn(ParseNode $n) => $o->setControlGroupContacts($n->getIntegerValue()),
            'endedAt' => fn(ParseNode $n) => $o->setEndedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'orderingShare' => fn(ParseNode $n) => $o->setOrderingShare($n->getObjectValue([ControlGroupComparison::class, 'createFromDiscriminatorValue'])),
            'ordersPerContact' => fn(ParseNode $n) => $o->setOrdersPerContact($n->getObjectValue([ControlGroupComparison::class, 'createFromDiscriminatorValue'])),
            'reportingCurrency' => fn(ParseNode $n) => $o->setReportingCurrency($n->getObjectValue([CurrencyCode::class, 'createFromDiscriminatorValue'])),
            'restContacts' => fn(ParseNode $n) => $o->setRestContacts($n->getIntegerValue()),
            'revenuePerContact' => fn(ParseNode $n) => $o->setRevenuePerContact($n->getObjectValue([ControlGroupComparison::class, 'createFromDiscriminatorValue'])),
            'share' => fn(ParseNode $n) => $o->setShare($n->getIntegerValue()),
            'startedAt' => fn(ParseNode $n) => $o->setStartedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the orderingShare property value. The share of the Contacts with at least one Order completed in the period, 0 to 1
     * @return ControlGroupComparison|null
    */
    public function getOrderingShare(): ?ControlGroupComparison {
        $val = $this->getBackingStore()->get('orderingShare');
        if (is_null($val) || $val instanceof ControlGroupComparison) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'orderingShare'");
    }

    /**
     * Gets the ordersPerContact property value. Orders completed in the period per Contact
     * @return ControlGroupComparison|null
    */
    public function getOrdersPerContact(): ?ControlGroupComparison {
        $val = $this->getBackingStore()->get('ordersPerContact');
        if (is_null($val) || $val instanceof ControlGroupComparison) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'ordersPerContact'");
    }

    /**
     * Gets the reportingCurrency property value. The Reporting currency the revenue is in; null until the first Order or an owner or adminsets it, and every revenue figure is zero until then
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
     * Gets the restContacts property value. Every other Contact
     * @return int|null
    */
    public function getRestContacts(): ?int {
        $val = $this->getBackingStore()->get('restContacts');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'restContacts'");
    }

    /**
     * Gets the revenuePerContact property value. Net revenue per Contact of the Orders' Movements in the period, in the minor unit of theReporting currency (cents for USD); Orders in another currency count nowhere
     * @return ControlGroupComparison|null
    */
    public function getRevenuePerContact(): ?ControlGroupComparison {
        $val = $this->getBackingStore()->get('revenuePerContact');
        if (is_null($val) || $val instanceof ControlGroupComparison) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revenuePerContact'");
    }

    /**
     * Gets the share property value. The percentage of the Contacts it held back
     * @return int|null
    */
    public function getShare(): ?int {
        $val = $this->getBackingStore()->get('share');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'share'");
    }

    /**
     * Gets the startedAt property value. When the period began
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
        $writer->writeIntegerValue('controlGroupContacts', $this->getControlGroupContacts());
        $writer->writeObjectValue('endedAt', $this->getEndedAt());
        $writer->writeObjectValue('orderingShare', $this->getOrderingShare());
        $writer->writeObjectValue('ordersPerContact', $this->getOrdersPerContact());
        $writer->writeObjectValue('reportingCurrency', $this->getReportingCurrency());
        $writer->writeIntegerValue('restContacts', $this->getRestContacts());
        $writer->writeObjectValue('revenuePerContact', $this->getRevenuePerContact());
        $writer->writeIntegerValue('share', $this->getShare());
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
     * Sets the controlGroupContacts property value. The Contacts in the Control group
     * @param int|null $value Value to set for the controlGroupContacts property.
    */
    public function setControlGroupContacts(?int $value): void {
        $this->getBackingStore()->set('controlGroupContacts', $value);
    }

    /**
     * Sets the endedAt property value. When it ended; null for the period that runs now
     * @param Timestamp|null $value Value to set for the endedAt property.
    */
    public function setEndedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('endedAt', $value);
    }

    /**
     * Sets the orderingShare property value. The share of the Contacts with at least one Order completed in the period, 0 to 1
     * @param ControlGroupComparison|null $value Value to set for the orderingShare property.
    */
    public function setOrderingShare(?ControlGroupComparison $value): void {
        $this->getBackingStore()->set('orderingShare', $value);
    }

    /**
     * Sets the ordersPerContact property value. Orders completed in the period per Contact
     * @param ControlGroupComparison|null $value Value to set for the ordersPerContact property.
    */
    public function setOrdersPerContact(?ControlGroupComparison $value): void {
        $this->getBackingStore()->set('ordersPerContact', $value);
    }

    /**
     * Sets the reportingCurrency property value. The Reporting currency the revenue is in; null until the first Order or an owner or adminsets it, and every revenue figure is zero until then
     * @param CurrencyCode|null $value Value to set for the reportingCurrency property.
    */
    public function setReportingCurrency(?CurrencyCode $value): void {
        $this->getBackingStore()->set('reportingCurrency', $value);
    }

    /**
     * Sets the restContacts property value. Every other Contact
     * @param int|null $value Value to set for the restContacts property.
    */
    public function setRestContacts(?int $value): void {
        $this->getBackingStore()->set('restContacts', $value);
    }

    /**
     * Sets the revenuePerContact property value. Net revenue per Contact of the Orders' Movements in the period, in the minor unit of theReporting currency (cents for USD); Orders in another currency count nowhere
     * @param ControlGroupComparison|null $value Value to set for the revenuePerContact property.
    */
    public function setRevenuePerContact(?ControlGroupComparison $value): void {
        $this->getBackingStore()->set('revenuePerContact', $value);
    }

    /**
     * Sets the share property value. The percentage of the Contacts it held back
     * @param int|null $value Value to set for the share property.
    */
    public function setShare(?int $value): void {
        $this->getBackingStore()->set('share', $value);
    }

    /**
     * Sets the startedAt property value. When the period began
     * @param DateTime|null $value Value to set for the startedAt property.
    */
    public function setStartedAt(?DateTime $value): void {
        $this->getBackingStore()->set('startedAt', $value);
    }

}
