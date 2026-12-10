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
 * Revenue per recipient (ADR 0191): the attributed revenue of a set of messages over its trackedmessages, in the Reporting currency. A message sent untracked, or whose tracking was withdrawnsince, counts on neither side, and an Order in another currency in no sum. A credit of a messagewhose tracking the Workspace's default withdrew stays in the attributed revenue(`MessageRevenue`) but not in `amount`, so `amount` equals the attributed revenue only while nowithdrawn message holds a credit, and is never above it. It is revenue per tracked message, notper Contact: a Contact who received two messages counts twice.
*/
class RevenuePerRecipient implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RevenuePerRecipient and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RevenuePerRecipient
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RevenuePerRecipient {
        return new RevenuePerRecipient();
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
     * Gets the amount property value. Net revenue of the Orders credited to clicks of the tracked messages, refunds included, in the minor unit of the Reporting currency
     * @return int|null
    */
    public function getAmount(): ?int {
        $val = $this->getBackingStore()->get('amount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'amount'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the creditClosesAt property value. When the Attribution window of the last tracked message closes, with the window in force now: until then an Order can still be credited and the figure still accrues. Null when no message is tracked.
     * @return Timestamp|null
    */
    public function getCreditClosesAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('creditClosesAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'creditClosesAt'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'amount' => fn(ParseNode $n) => $o->setAmount($n->getIntegerValue()),
            'creditClosesAt' => fn(ParseNode $n) => $o->setCreditClosesAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'reportingCurrency' => fn(ParseNode $n) => $o->setReportingCurrency($n->getObjectValue([CurrencyCode::class, 'createFromDiscriminatorValue'])),
            'trackedMessages' => fn(ParseNode $n) => $o->setTrackedMessages($n->getIntegerValue()),
            'value' => fn(ParseNode $n) => $o->setValue($n->getObjectValue([RevenuePerRecipient_value::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the reportingCurrency property value. The Reporting currency, null until the first order or an owner or admin sets it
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
     * Gets the trackedMessages property value. The messages that went out tracked and whose tracking was not withdrawn since, the denominator
     * @return int|null
    */
    public function getTrackedMessages(): ?int {
        $val = $this->getBackingStore()->get('trackedMessages');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'trackedMessages'");
    }

    /**
     * Gets the value property value. `amount` over `trackedMessages`, in the minor unit of the Reporting currency, unrounded; null with no Reporting currency or no tracked message
     * @return RevenuePerRecipient_value|null
    */
    public function getValue(): ?RevenuePerRecipient_value {
        $val = $this->getBackingStore()->get('value');
        if (is_null($val) || $val instanceof RevenuePerRecipient_value) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'value'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('amount', $this->getAmount());
        $writer->writeObjectValue('creditClosesAt', $this->getCreditClosesAt());
        $writer->writeObjectValue('reportingCurrency', $this->getReportingCurrency());
        $writer->writeIntegerValue('trackedMessages', $this->getTrackedMessages());
        $writer->writeObjectValue('value', $this->getValue());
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
     * Sets the amount property value. Net revenue of the Orders credited to clicks of the tracked messages, refunds included, in the minor unit of the Reporting currency
     * @param int|null $value Value to set for the amount property.
    */
    public function setAmount(?int $value): void {
        $this->getBackingStore()->set('amount', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the creditClosesAt property value. When the Attribution window of the last tracked message closes, with the window in force now: until then an Order can still be credited and the figure still accrues. Null when no message is tracked.
     * @param Timestamp|null $value Value to set for the creditClosesAt property.
    */
    public function setCreditClosesAt(?Timestamp $value): void {
        $this->getBackingStore()->set('creditClosesAt', $value);
    }

    /**
     * Sets the reportingCurrency property value. The Reporting currency, null until the first order or an owner or admin sets it
     * @param CurrencyCode|null $value Value to set for the reportingCurrency property.
    */
    public function setReportingCurrency(?CurrencyCode $value): void {
        $this->getBackingStore()->set('reportingCurrency', $value);
    }

    /**
     * Sets the trackedMessages property value. The messages that went out tracked and whose tracking was not withdrawn since, the denominator
     * @param int|null $value Value to set for the trackedMessages property.
    */
    public function setTrackedMessages(?int $value): void {
        $this->getBackingStore()->set('trackedMessages', $value);
    }

    /**
     * Sets the value property value. `amount` over `trackedMessages`, in the minor unit of the Reporting currency, unrounded; null with no Reporting currency or no tracked message
     * @param RevenuePerRecipient_value|null $value Value to set for the value property.
    */
    public function setValue(?RevenuePerRecipient_value $value): void {
        $this->getBackingStore()->set('value', $value);
    }

}
