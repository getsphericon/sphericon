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
 * The Orders credited to one Broadcast or Automation and the net revenue of their Movements(ADR 0064), in the Reporting currency, read from the Movements and never stored: a refundlowers `amount` on its own day. Orders in another currency are counted in neither field.
*/
class MessageRevenue implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new MessageRevenue and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return MessageRevenue
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): MessageRevenue {
        return new MessageRevenue();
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
     * Gets the amount property value. Net revenue of those Orders, in the minor unit of the Reporting currency (cents for USD)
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'amount' => fn(ParseNode $n) => $o->setAmount($n->getIntegerValue()),
            'orders' => fn(ParseNode $n) => $o->setOrders($n->getIntegerValue()),
            'reportingCurrency' => fn(ParseNode $n) => $o->setReportingCurrency($n->getObjectValue([CurrencyCode::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the orders property value. Orders completed that are credited to it, in the Reporting currency
     * @return int|null
    */
    public function getOrders(): ?int {
        $val = $this->getBackingStore()->get('orders');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'orders'");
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('amount', $this->getAmount());
        $writer->writeIntegerValue('orders', $this->getOrders());
        $writer->writeObjectValue('reportingCurrency', $this->getReportingCurrency());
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
     * Sets the amount property value. Net revenue of those Orders, in the minor unit of the Reporting currency (cents for USD)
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
     * Sets the orders property value. Orders completed that are credited to it, in the Reporting currency
     * @param int|null $value Value to set for the orders property.
    */
    public function setOrders(?int $value): void {
        $this->getBackingStore()->set('orders', $value);
    }

    /**
     * Sets the reportingCurrency property value. The Reporting currency, null until the first order or an owner or admin sets it; every figure is zero until then
     * @param CurrencyCode|null $value Value to set for the reportingCurrency property.
    */
    public function setReportingCurrency(?CurrencyCode $value): void {
        $this->getBackingStore()->set('reportingCurrency', $value);
    }

}
